package control

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/core"
	"github.com/shaheeranser/elci/internal/engine"
	"github.com/shaheeranser/elci/internal/engine/stub"
)

type engineProbe func(context.Context) (engine.State, error)

func (probe engineProbe) State(ctx context.Context) (engine.State, error) { return probe(ctx) }

type searchParser struct{}

func (searchParser) Parse(_ context.Context, kind core.Kind, _ string, _ time.Time) (json.RawMessage, error) {
	if kind != core.Search {
		return nil, errors.New("expected search route")
	}
	return json.RawMessage(`{"text":"pictures"}`), nil
}

func TestDaemonReportsStubEngineStateAndInterpretsWithStubParser(t *testing.T) {
	fixture, err := stub.New()
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := core.NewInterpreter(searchParser{}, config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	service := Service{Interpreter: interpreter, Engine: fixture}
	state, err := fixture.State(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got, err := daemonExchange(t, service, request{Op: "state"})
	var decoded engine.State
	if err != nil || json.Unmarshal(got.Parsed, &decoded) != nil ||
		decoded.WatcherHealthy != state.WatcherHealthy || decoded.Model != state.Model || !decoded.AsOf.Equal(state.AsOf) {
		t.Fatalf("daemon state %+v, error %v, want %+v", decoded, err, state)
	}
	got, err = daemonExchange(t, service, request{Op: "interpret", Input: "find pictures"})
	if err != nil || got.Kind != core.Search ||
		string(got.Parsed) != `{"ext":["jpg","jpeg","png"],"text":"pictures"}` {
		t.Fatalf("daemon interpretation %+v, error %v", got, err)
	}
}

func TestDaemonPreservesTypedUnhealthyEngineState(t *testing.T) {
	service := Service{Engine: engineProbe(func(context.Context) (engine.State, error) {
		return engine.State{}, engine.NewError("state", engine.ErrUnreachable, errors.New("engine down"))
	})}
	if _, err := daemonExchange(t, service, request{Op: "state"}); !errors.Is(err, engine.ErrUnreachable) {
		t.Fatalf("daemon state error = %v, want typed unreachable", err)
	}
	if result, err := daemonExchange(t, service, request{Op: "ping"}); err != nil || string(result.Parsed) != `{"status":"ready"}` {
		t.Fatalf("daemon health depended on sidecar: %+v, %v", result, err)
	}
}

func daemonExchange(t *testing.T, service Service, call request) (Result, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	client, server := net.Pipe()
	defer client.Close()
	defer server.Close()
	if err := client.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		service.Handle(ctx, server)
	}()
	result, err := exchangeRequest(client, call, ClientPrompts{})
	<-done
	return result, err
}
