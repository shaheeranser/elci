package control

import (
	"context"
	"net"
	"slices"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/core"
)

// T3 (R6, orchestrator side): a confirmed alias that matched the input is
// reported to the client, so the interpretation names the terms Elçi expanded.
func TestInterpretReportsMatchedAliases(t *testing.T) {
	settings := config.Config{
		Aliases: []config.Alias{
			{Term: "resume", Expansion: "cv", Confirmed: true},
			{Term: "unconfirmed", Expansion: "no", Confirmed: false},
		},
	}
	interpreter, err := core.NewInterpreter(searchParser{}, settings)
	if err != nil {
		t.Fatal(err)
	}
	service := Service{Interpreter: interpreter}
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
	result, err := exchange(client, "find my resume", ClientPrompts{})
	<-done
	if err != nil {
		t.Fatalf("interpret error: %v", err)
	}
	if result.Kind != core.Search {
		t.Fatalf("kind = %s, want search_parse", result.Kind)
	}
	if !slices.Equal(result.MatchedAliases, []string{"resume"}) {
		t.Fatalf("matched aliases = %v, want [resume]", result.MatchedAliases)
	}
}
