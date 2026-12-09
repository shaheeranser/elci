package control

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

type example struct {
	Text string `json:"text"`
}

func TestWireReadsOneLineAtATime(t *testing.T) {
	buffer := bytes.NewBufferString("{\"text\":\"line\\nbreak\"}\n{\"text\":\"next\"}\n")
	wire := newWire(buffer)
	for _, want := range []string{"line\nbreak", "next"} {
		var result example
		if err := wire.read(&result); err != nil || result.Text != want {
			t.Fatalf("read %+v, %v; want %q", result, err, want)
		}
	}
}

func TestWireRejectsInvalidFrames(t *testing.T) {
	for _, input := range []string{
		strings.Repeat("x", MaxMessageBytes+1) + "\n",
		"{\"text\":\"truncated\"}",
		"{} {}\n",
		"null\n",
		"{\"unknown\":true}\n",
	} {
		var result example
		if err := newWire(bytes.NewBufferString(input)).read(&result); err == nil || err == io.EOF {
			t.Fatalf("accepted invalid frame of length %d, error %v", len(input), err)
		}
	}
}
