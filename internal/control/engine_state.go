package control

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/shaheeranser/elci/internal/engine"
)

func (service Service) engineState(ctx context.Context) response {
	if service.Engine == nil {
		return response{Type: "result", Code: "engine_unsupported", Error: "engine state is not configured"}
	}
	state, err := service.Engine.State(ctx)
	if err != nil {
		frame := response{Type: "result", Error: err.Error()}
		switch {
		case errors.Is(err, engine.ErrTimeout):
			frame.Code = "engine_timeout"
		case errors.Is(err, engine.ErrAuthFailed):
			frame.Code = "engine_auth_failed"
		case errors.Is(err, engine.ErrUnreachable):
			frame.Code = "engine_unreachable"
		case errors.Is(err, engine.ErrUnsupported):
			frame.Code = "engine_unsupported"
		}
		return frame
	}
	data, err := json.Marshal(state)
	if err != nil {
		return response{Type: "result", Error: err.Error()}
	}
	return response{Type: "result", Result: data}
}

// EngineStatus requests the engine state without invoking the parser.
func EngineStatus(ctx context.Context, path string) (engine.State, error) {
	result, err := requestDaemon(ctx, path, request{Op: "state"}, ClientPrompts{})
	if err != nil {
		return engine.State{}, err
	}
	var state engine.State
	if err := json.Unmarshal(result.Parsed, &state); err != nil {
		return engine.State{}, err
	}
	return state, nil
}

func replyError(reply response) error {
	message := errors.New(reply.Error)
	switch reply.Code {
	case "engine_timeout":
		return errors.Join(engine.ErrTimeout, message)
	case "engine_auth_failed":
		return errors.Join(engine.ErrAuthFailed, message)
	case "engine_unreachable":
		return errors.Join(engine.ErrUnreachable, message)
	case "engine_unsupported":
		return errors.Join(engine.ErrUnsupported, message)
	default:
		return message
	}
}
