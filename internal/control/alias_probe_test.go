package control

import (
	"context"
	"encoding/json"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/core"
)

type fakeTracer struct {
	query  string
	traces []AliasTrace
	err    error
}

func (tracer *fakeTracer) TraceAliases(_ context.Context, query string) ([]AliasTrace, error) {
	tracer.query = query
	return tracer.traces, tracer.err
}

func probeResponse(t *testing.T, service Service, input string) response {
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
	wire := newWire(client)
	if err := wire.write(request{Op: "alias_probe", Input: input}); err != nil {
		t.Fatal(err)
	}
	var reply response
	if err := wire.read(&reply); err != nil {
		t.Fatal(err)
	}
	<-done
	if reply.Type != "result" || reply.Error != "" {
		t.Fatalf("probe reply %+v", reply)
	}
	return reply
}

// T3 (R6): the alias-probe operation records the double expansion — which
// aliases Elçi matched and which the engine reported — in debug output.
func TestAliasProbeRecordsBothLayers(t *testing.T) {
	interpreter, err := core.NewInterpreter(searchParser{}, config.Config{
		Aliases: []config.Alias{{Term: "resume", Expansion: "cv", Confirmed: true}},
	})
	if err != nil {
		t.Fatal(err)
	}
	tracer := &fakeTracer{traces: []AliasTrace{
		{Kind: "alias", Label: "Alias: mintgrove", Source: "mintgrove"},
	}}
	service := Service{Interpreter: interpreter, Tracer: tracer}
	reply := probeResponse(t, service, "find my resume")
	var probe struct {
		Query          string       `json:"query"`
		ElciAliases    []string     `json:"elci_aliases"`
		EngineTrace    string       `json:"engine_trace"`
		KensakuAliases []AliasTrace `json:"kensaku_aliases"`
	}
	if err := json.Unmarshal(reply.Result, &probe); err != nil {
		t.Fatalf("probe result %s: %v", reply.Result, err)
	}
	if probe.Query != "find my resume" {
		t.Fatalf("canonical query = %q", probe.Query)
	}
	if !slices.Equal(probe.ElciAliases, []string{"resume"}) {
		t.Fatalf("elci aliases = %v", probe.ElciAliases)
	}
	if probe.EngineTrace != "ok" || len(probe.KensakuAliases) != 1 || probe.KensakuAliases[0].Source != "mintgrove" {
		t.Fatalf("engine trace %q, aliases %+v", probe.EngineTrace, probe.KensakuAliases)
	}
	if tracer.query != "find my resume" {
		t.Fatalf("engine traced %q", tracer.query)
	}
}

func TestAliasProbeWithoutTracerReportsUnconfigured(t *testing.T) {
	interpreter, err := core.NewInterpreter(searchParser{}, config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	reply := probeResponse(t, Service{Interpreter: interpreter}, "find my resume")
	var probe struct {
		EngineTrace    string       `json:"engine_trace"`
		KensakuAliases []AliasTrace `json:"kensaku_aliases"`
	}
	if err := json.Unmarshal(reply.Result, &probe); err != nil {
		t.Fatalf("probe result %s: %v", reply.Result, err)
	}
	if probe.EngineTrace != "unconfigured" || probe.KensakuAliases != nil {
		t.Fatalf("engine trace %q, aliases %+v", probe.EngineTrace, probe.KensakuAliases)
	}
}

func TestAliasProbeRejectsNonSearchRoutes(t *testing.T) {
	interpreter, err := core.NewInterpreter(searchParser{}, config.Config{})
	if err != nil {
		t.Fatal(err)
	}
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
		Service{Interpreter: interpreter}.Handle(ctx, server)
	}()
	wire := newWire(client)
	if err := wire.write(request{Op: "alias_probe", Input: "delete my files"}); err != nil {
		t.Fatal(err)
	}
	var reply response
	if err := wire.read(&reply); err != nil {
		t.Fatal(err)
	}
	<-done
	if reply.Error == "" {
		t.Fatalf("refusal route accepted by the alias probe: %+v", reply)
	}
}
