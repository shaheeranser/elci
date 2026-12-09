package core

import (
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestActionExecutorChecksWhitelistAndConfirmation(t *testing.T) {
	whitelist, err := os.Open("../../eval/whitelist.json")
	if err != nil {
		t.Fatal(err)
	}
	defer whitelist.Close()

	want := []string{"gsettings", "set", "org.gnome.desktop.interface", "color-scheme", "prefer-dark"}
	calls := 0
	executor, err := NewActionExecutor(whitelist, func(_ context.Context, command []string) ([]byte, error) {
		calls++
		if !slices.Equal(command, want) {
			t.Fatalf("command %v, want %v", command, want)
		}
		return []byte("fixture output"), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name    string
		value   string
		confirm ConfirmAction
		wantErr error
	}{
		{"value outside the whitelist", "dark", nil, ErrActionNotAllowed},
		{"no confirmation", "prefer-dark", nil, ErrActionDenied},
		{"declined", "prefer-dark", func(context.Context, []string) (bool, error) { return false, nil }, ErrActionDenied},
		{"confirmed", "prefer-dark", func(_ context.Context, command []string) (bool, error) {
			if !slices.Equal(command, want) {
				t.Fatalf("confirmed command %v, want %v", command, want)
			}
			command[4] = "prefer-light"
			return true, nil
		}, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			before := calls
			result, err := executor.Execute(context.Background(), ActionOutput{Key: colorScheme, Value: tc.value}, ActionApprovals{Confirm: tc.confirm})
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v; want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				if result.Ran || calls != before {
					t.Fatal("unapproved action was executed")
				}
				return
			}
			if calls != before+1 || !result.Ran || result.Output != "fixture output" || !slices.Equal(result.Command, want) {
				t.Fatalf("wrong execution result %+v (calls %d)", result, calls)
			}
		})
	}
}

func TestActionExecutorProtectsReadOnlySettings(t *testing.T) {
	policy := strings.NewReader(`{"keys":[{"key":"org.test.settings fixture","values":["value"],"readonly":true}]}`)
	executor, err := NewActionExecutor(policy, func(context.Context, []string) ([]byte, error) {
		t.Fatal("attempted to change a read-only setting")
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	confirm := func(context.Context, []string) (bool, error) {
		t.Fatal("read-only write reached confirmation")
		return false, nil
	}
	_, err = executor.Execute(context.Background(), ActionOutput{Key: "org.test.settings fixture", Value: "value"}, ActionApprovals{Confirm: confirm})
	if !errors.Is(err, ErrActionNotAllowed) {
		t.Fatalf("got %v, want %v", err, ErrActionNotAllowed)
	}
}

func TestProtectedActionRequiresAuthenticator(t *testing.T) {
	policy := strings.NewReader(`{"keys":[{"key":"org.test.settings fixture","values":["value"],"protected":true}]}`)
	runs := 0
	executor, err := NewActionExecutor(policy, func(context.Context, []string) ([]byte, error) {
		runs++
		return nil, nil
	})
	if err != nil {
		t.Fatal(err)
	}
	approvals := ActionApprovals{Confirm: func(context.Context, []string) (bool, error) {
		t.Fatal("protected action reached routine confirmation")
		return true, nil
	}}
	action := ActionOutput{Key: "org.test.settings fixture", Value: "value"}
	if _, err := executor.Execute(context.Background(), action, approvals); !errors.Is(err, ErrActionDenied) {
		t.Fatalf("no authenticator: %v", err)
	}
	calls := 0
	approvals.Authenticate = func(context.Context, []string) (bool, error) {
		calls++
		return true, nil
	}
	if result, err := executor.Execute(context.Background(), action, approvals); err != nil || !result.Ran || runs != 1 || calls != 1 {
		t.Fatalf("got %+v, %v, %d authentication calls, %d runs", result, err, calls, runs)
	}
}
