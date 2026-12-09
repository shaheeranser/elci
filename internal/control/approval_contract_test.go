package control

import (
	"context"
	"net"
	"strings"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/core"
)

func TestClientApprovalCannotAuthorizeProtectedAction(t *testing.T) {
	interpreter, err := core.NewInterpreter(fixtureParser{}, config.Config{})
	if err != nil {
		t.Fatal(err)
	}
	const policy = `{"keys":[{"key":"org.gnome.desktop.interface color-scheme","values":["prefer-dark"],"protected":true}]}`
	runs, authentications := 0, 0
	executor, err := core.NewActionExecutor(strings.NewReader(policy), func(context.Context, []string) ([]byte, error) {
		runs++
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	service := Service{Interpreter: interpreter, Actions: executor, Authenticate: func(context.Context, []string) (bool, error) {
		authentications++
		return true, nil
	}}

	client, server := net.Pipe()
	defer client.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer server.Close()
		service.Handle(context.Background(), server)
	}()
	if err := client.SetDeadline(time.Now().Add(time.Second)); err != nil {
		t.Fatal(err)
	}
	wire := newWire(client)
	if err := wire.write(request{Op: "interpret", Input: "switch to dark mode"}); err != nil {
		t.Fatal(err)
	}
	var proposal response
	if err := wire.read(&proposal); err != nil || proposal.Type != "authenticate" {
		t.Fatalf("protected proposal = %+v, %v", proposal, err)
	}
	if err := wire.write(answer{Decision: "approve"}); err != nil {
		t.Fatal(err)
	}
	var result response
	if err := wire.read(&result); err != nil {
		t.Fatal(err)
	}
	<-done
	if result.Type != "result" || result.Error == "" || result.Action == nil ||
		result.Action.Ran || runs != 0 || authentications != 0 {
		t.Fatalf("protected action accepted ordinary approval: %+v, %d runs, %d authentications",
			result, runs, authentications)
	}
}
