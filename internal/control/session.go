package control

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/shaheeranser/elci/internal/core"
	"github.com/shaheeranser/elci/internal/engine"
)

type request struct {
	Op    string `json:"op"`
	Input string `json:"input,omitempty"`
}

type answer struct {
	Decision string `json:"decision"`
}

type response struct {
	Type           string             `json:"type"`
	Result         json.RawMessage    `json:"result,omitempty"`
	Kind           core.Kind          `json:"kind,omitempty"`
	MatchedAliases []string           `json:"matched_aliases,omitempty"`
	Command        []string           `json:"command,omitempty"`
	Action         *core.ActionResult `json:"action,omitempty"`
	Error          string             `json:"error,omitempty"`
	Code           string             `json:"code,omitempty"`
}

type Service struct {
	Interpreter  core.Interpreter
	Engine       engine.StateReader
	Actions      *core.ActionExecutor
	Authenticate core.ConfirmAction
	Tracer       AliasTracer
}

// AliasTrace is one engine-side alias attribution from a trace query.
type AliasTrace struct {
	Kind   string `json:"kind"`
	Label  string `json:"label,omitempty"`
	Source string `json:"source,omitempty"`
}

// AliasTracer reports which aliases the search engine itself expanded.
type AliasTracer interface {
	TraceAliases(ctx context.Context, query string) ([]AliasTrace, error)
}

func (service Service) Handle(ctx context.Context, conn net.Conn) {
	wire := newWire(conn)
	reply := func(frame response) {
		if err := wire.write(frame); errors.Is(err, errMessageTooLarge) && ctx.Err() == nil {
			wire.write(response{Type: "result", Error: "could not send control response"})
		}
	}
	var call request
	if err := wire.read(&call); err != nil {
		reply(response{Type: "result", Error: err.Error()})
		return
	}
	switch call.Op {
	case "ping":
		reply(response{Type: "result", Result: json.RawMessage(`{"status":"ready"}`)})
	case "state":
		reply(service.engineState(ctx))
	case "interpret":
		result, err := service.Interpreter.Interpret(ctx, call.Input, time.Now())
		if err != nil {
			reply(response{Type: "result", Error: err.Error()})
			return
		}
		if result.Kind == core.Action {
			reply(service.runAction(ctx, wire, result.Parsed))
			return
		}
		reply(response{Type: "result", Kind: result.Kind, MatchedAliases: result.Expanded, Result: result.Parsed})
	case "alias_probe":
		reply(service.aliasProbe(ctx, call.Input))
	default:
		reply(response{Type: "result", Error: "unknown control operation"})
	}
}

// aliasProbe records the double expansion in debug output (R6): the aliases
// Elçi matched and the engine's trace for the same canonical query.
func (service Service) aliasProbe(ctx context.Context, input string) response {
	query, matched, err := service.Interpreter.ProbeSearchAliases(input)
	if err != nil {
		return response{Type: "result", Error: err.Error()}
	}
	probe := struct {
		Query          string       `json:"query"`
		ElciAliases    []string     `json:"elci_aliases"`
		EngineTrace    string       `json:"engine_trace"`
		KensakuAliases []AliasTrace `json:"kensaku_aliases,omitempty"`
	}{Query: query, ElciAliases: matched, EngineTrace: "unconfigured"}
	if service.Tracer != nil {
		probe.EngineTrace = "ok"
		if traces, err := service.Tracer.TraceAliases(ctx, query); err != nil {
			probe.EngineTrace = "error: " + err.Error()
		} else {
			probe.KensakuAliases = traces
		}
	}
	encoded, err := json.Marshal(probe)
	if err != nil {
		return response{Type: "result", Error: err.Error()}
	}
	return response{Type: "result", Result: encoded}
}

func (service Service) runAction(ctx context.Context, wire wire, parsed json.RawMessage) response {
	frame := response{Type: "result", Kind: core.Action}
	if service.Actions == nil {
		frame.Error = "desktop actions require a configured whitelist"
		return frame
	}
	var action core.ActionOutput
	if err := json.Unmarshal(parsed, &action); err != nil {
		frame.Error = "invalid desktop action"
		return frame
	}
	approvals := core.ActionApprovals{
		Confirm: func(_ context.Context, command []string) (bool, error) {
			return ask(wire, "confirm", command, "approve")
		},
	}
	if service.Authenticate != nil {
		approvals.Authenticate = func(ctx context.Context, command []string) (bool, error) {
			ready, err := ask(wire, "authenticate", command, "ready")
			if err != nil || !ready {
				return false, err
			}
			return service.Authenticate(ctx, command)
		}
	}
	result, err := service.Actions.Execute(ctx, action, approvals)
	if len(result.Command) > 0 {
		frame.Action = &result
	}
	if err != nil {
		frame.Error = err.Error()
	}
	return frame
}

func ask(wire wire, kind string, command []string, affirmative string) (bool, error) {
	if err := wire.write(response{Type: kind, Command: command}); err != nil {
		return false, err
	}
	var confirmation answer
	if err := wire.read(&confirmation); err != nil {
		return false, err
	}
	switch confirmation.Decision {
	case affirmative:
		return true, nil
	case "decline":
		return false, nil
	default:
		return false, errors.New("invalid action confirmation")
	}
}

type ClientPrompts struct {
	Confirm       func([]string) (bool, error)
	ShowProtected func([]string) error
}

type Result struct {
	Kind           core.Kind
	Parsed         json.RawMessage
	MatchedAliases []string
	Action         *core.ActionResult
}

// Request attaches to the local daemon. The client can signal readiness for
// OS authentication while the server independently checks authorization.
func Request(ctx context.Context, path, input string, prompts ClientPrompts) (Result, error) {
	return requestDaemon(ctx, path, inputRequest(input), prompts)
}

// AliasProbe asks the daemon which aliases both layers would match for a
// query, without invoking the parser (R6 debug output).
func AliasProbe(ctx context.Context, path, input string) (json.RawMessage, error) {
	result, err := requestDaemon(ctx, path, request{Op: "alias_probe", Input: input}, ClientPrompts{})
	return result.Parsed, err
}

func requestDaemon(ctx context.Context, path string, call request, prompts ClientPrompts) (Result, error) {
	ctx, cancel := context.WithTimeout(ctx, sessionTimeout)
	defer cancel()
	var dialer net.Dialer
	conn, err := dialer.DialContext(ctx, "unix", path)
	if err != nil {
		return Result{}, fmt.Errorf("attach to Elçi: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	return exchangeRequest(conn, call, prompts)
}

// exchange also serves the existing in-memory conversation tests.
func exchange(conn net.Conn, input string, prompts ClientPrompts) (Result, error) {
	return exchangeRequest(conn, inputRequest(input), prompts)
}

func inputRequest(input string) request {
	if strings.TrimSpace(input) == "" {
		return request{Op: "ping"}
	}
	return request{Op: "interpret", Input: input}
}

func exchangeRequest(conn net.Conn, call request, prompts ClientPrompts) (Result, error) {
	wire := newWire(conn)
	if err := wire.write(call); err != nil {
		return Result{}, err
	}
	var reply response
	if err := wire.read(&reply); err != nil {
		return Result{}, err
	}
	if reply.Type == "confirm" || reply.Type == "authenticate" {
		decision := "decline"
		switch {
		case reply.Type == "confirm" && prompts.Confirm != nil:
			approved, err := prompts.Confirm(reply.Command)
			if err != nil {
				return Result{}, err
			}
			if approved {
				decision = "approve"
			}
		case reply.Type == "authenticate" && prompts.ShowProtected != nil:
			if err := prompts.ShowProtected(reply.Command); err != nil {
				return Result{}, err
			}
			decision = "ready"
		}
		if err := wire.write(answer{Decision: decision}); err != nil {
			return Result{}, err
		}
		reply = response{}
		if err := wire.read(&reply); err != nil {
			return Result{}, err
		}
	}
	if reply.Type != "result" {
		return Result{}, errors.New("unexpected daemon response")
	}
	result := Result{Kind: reply.Kind, Parsed: reply.Result, MatchedAliases: reply.MatchedAliases, Action: reply.Action}
	if reply.Error != "" {
		return result, replyError(reply)
	}
	return result, nil
}
