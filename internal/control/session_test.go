package control

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/shaheeranser/elci/internal/config"
	"github.com/shaheeranser/elci/internal/core"
)

type fixtureParser struct{}

func (fixtureParser) Parse(_ context.Context, kind core.Kind, _ string, _ time.Time) (json.RawMessage, error) {
	if kind != core.Action {
		return nil, errors.New("expected action")
	}
	return json.RawMessage(`{"key":"org.gnome.desktop.interface color-scheme","value":"dark"}`), nil
}

func TestActionConversation(t *testing.T) {
	want := []string{"gsettings", "set", "org.gnome.desktop.interface", "color-scheme", "prefer-dark"}
	for _, tc := range []struct {
		name          string
		protected     bool
		answer        bool
		authorize     bool
		wantRun       bool
		wantAuthCalls int
	}{
		{name: "routine approval", answer: true, wantRun: true},
		{name: "routine rejection"},
		{name: "protected approval", protected: true, authorize: true, wantRun: true, wantAuthCalls: 1},
		{name: "protected rejection", protected: true, authorize: false, wantAuthCalls: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			interpreter, err := core.NewInterpreter(fixtureParser{}, config.Config{})
			if err != nil {
				t.Fatal(err)
			}
			policy := `{"keys":[{"key":"org.gnome.desktop.interface color-scheme","values":["prefer-dark"]}]}`
			if tc.protected {
				policy = strings.Replace(policy, `"values":`, `"protected":true,"values":`, 1)
			}
			runs, auth := 0, 0
			executor, err := core.NewActionExecutor(strings.NewReader(policy), func(_ context.Context, command []string) ([]byte, error) {
				runs++
				if !slices.Equal(command, want) {
					t.Errorf("unexpected command %v", command)
				}
				return []byte("fixture output"), nil
			})
			if err != nil {
				t.Fatal(err)
			}
			service := Service{Interpreter: interpreter, Actions: executor, Authenticate: func(_ context.Context, command []string) (bool, error) {
				auth++
				if !slices.Equal(command, want) {
					t.Errorf("OS authorization got command %v", command)
				}
				return tc.authorize, nil
			}}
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
			confirmations, presentations := 0, 0
			result, err := exchange(client, "switch to dark mode", ClientPrompts{
				Confirm: func(command []string) (bool, error) {
					confirmations++
					if !slices.Equal(command, want) {
						t.Errorf("confirming unexpected command %v", command)
					}
					return tc.answer, nil
				},
				ShowProtected: func(command []string) error {
					presentations++
					if !slices.Equal(command, want) {
						t.Errorf("showing unexpected command %v", command)
					}
					return nil
				},
			})
			<-done
			if (err == nil) != tc.wantRun || result.Action == nil || result.Action.Ran != tc.wantRun {
				t.Fatalf("result %+v error %v", result, err)
			}
			if tc.wantRun && (runs != 1 || result.Action.Output != "fixture output") {
				t.Fatalf("run count %d, result %+v", runs, result.Action)
			}
			if !tc.wantRun && (runs != 0 || err.Error() != core.ErrActionDenied.Error()) {
				t.Fatalf("unexpected denial behavior: %d runs, %v", runs, err)
			}
			if auth != tc.wantAuthCalls || (tc.protected && (confirmations != 0 || presentations != 1)) ||
				(!tc.protected && (confirmations != 1 || presentations != 0)) {
				t.Fatalf("got %d auth calls, %d confirmations, %d protected presentations", auth, confirmations, presentations)
			}
		})
	}
}
