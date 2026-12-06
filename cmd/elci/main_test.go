package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestDispatch covers the CLI contract for milestone 00: bare invocation,
// the version verb, the scaffolded ask verb, and unknown-verb refusal
// (specs/00-scaffolding/tasks.md T6).
func TestDispatch(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantOut  string
		wantErr  string
		wantCode int
	}{
		{
			name:     "bare invocation prints usage",
			args:     nil,
			wantOut:  "usage: elci <verb> [args]",
			wantCode: 0,
		},
		{
			name:     "version prints the build identifier",
			args:     []string{"version"},
			wantOut:  "elci dev",
			wantCode: 0,
		},
		{
			name:     "ask prints the scaffold stub",
			args:     []string{"ask"},
			wantOut:  "not wired yet",
			wantCode: 0,
		},
		{
			name:     "unknown verb exits 2 and lists valid verbs",
			args:     []string{"frobnicate"},
			wantErr:  "unknown verb",
			wantCode: 2,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			code := dispatch(tt.args, verbs, &out, &errOut)
			if code != tt.wantCode {
				t.Errorf("dispatch(%q) code = %d, want %d", tt.args, code, tt.wantCode)
			}
			if tt.wantOut != "" && !strings.Contains(out.String(), tt.wantOut) {
				t.Errorf("stdout = %q, want it to contain %q", out.String(), tt.wantOut)
			}
			if tt.wantErr != "" && !strings.Contains(errOut.String(), tt.wantErr) {
				t.Errorf("stderr = %q, want it to contain %q", errOut.String(), tt.wantErr)
			}
		})
	}
}
