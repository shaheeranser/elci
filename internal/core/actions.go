package core

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"regexp"
	"slices"
	"strings"
)

var ErrActionDenied = errors.New("desktop action declined")
var ErrActionNotAllowed = errors.New("desktop action outside whitelist")

type actionRule struct {
	Key       string   `json:"key"`
	Values    []string `json:"values"`
	ReadOnly  bool     `json:"readonly"`
	Protected bool     `json:"protected"`
}

type ActionResult struct {
	Command []string `json:"command"`
	Output  string   `json:"output"`
	Ran     bool     `json:"ran"`
}

type ConfirmAction func(context.Context, []string) (bool, error)
type RunAction func(context.Context, []string) ([]byte, error)

type ActionApprovals struct {
	Confirm      ConfirmAction
	Authenticate ConfirmAction
}

type ActionExecutor struct {
	rules map[string]actionRule
	run   RunAction
}

var schemaName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*(\.[A-Za-z][A-Za-z0-9_-]*)+$`)
var settingName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func NewActionExecutor(whitelist io.Reader, run RunAction) (*ActionExecutor, error) {
	var policy struct {
		Keys []actionRule `json:"keys"`
	}
	decoder := json.NewDecoder(whitelist)
	if err := decoder.Decode(&policy); err != nil {
		return nil, fmt.Errorf("read action whitelist: %w", err)
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		return nil, errors.New("action whitelist must contain one JSON object")
	}
	if len(policy.Keys) == 0 {
		return nil, errors.New("action whitelist has no keys")
	}
	rules := make(map[string]actionRule, len(policy.Keys))
	for _, rule := range policy.Keys {
		schema, setting, found := strings.Cut(rule.Key, " ")
		if !found || !schemaName.MatchString(schema) || !settingName.MatchString(setting) {
			return nil, fmt.Errorf("invalid whitelist key %q", rule.Key)
		}
		if _, duplicate := rules[rule.Key]; duplicate {
			return nil, fmt.Errorf("duplicate whitelist key %q", rule.Key)
		}
		rules[rule.Key] = rule
	}
	if run == nil {
		run = func(ctx context.Context, command []string) ([]byte, error) {
			return exec.CommandContext(ctx, command[0], command[1:]...).CombinedOutput()
		}
	}
	return &ActionExecutor{rules: rules, run: run}, nil
}

// Execute checks the exact key and value before requesting approval for a write.
func (executor *ActionExecutor) Execute(ctx context.Context, action ActionOutput, approvals ActionApprovals) (ActionResult, error) {
	rule, known := executor.rules[action.Key]
	if !known || rule.ReadOnly || !slices.Contains(rule.Values, action.Value) {
		return ActionResult{}, ErrActionNotAllowed
	}
	schema, setting, _ := strings.Cut(action.Key, " ")
	command := []string{"gsettings", "set", schema, setting, action.Value}
	result := ActionResult{Command: slices.Clone(command)}
	confirm := approvals.Confirm
	if rule.Protected {
		confirm = approvals.Authenticate
	}
	if confirm == nil {
		return result, ErrActionDenied
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	approved, err := confirm(ctx, slices.Clone(command))
	if err != nil {
		return result, fmt.Errorf("confirm desktop action: %w", err)
	}
	if !approved {
		return result, ErrActionDenied
	}
	if err := ctx.Err(); err != nil {
		return result, err
	}
	output, err := executor.run(ctx, command)
	result.Output, result.Ran = string(output), true
	if err != nil {
		return result, fmt.Errorf("run gsettings: %w", err)
	}
	return result, nil
}
