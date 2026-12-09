package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrepareInputsUsesRuntimeNormaliser(t *testing.T) {
	tasks := filepath.Join(t.TempDir(), "cases.jsonl")
	data := "{\"id\":\"one\",\"kind\":\"search_parse\",\"input\":\"tasveerain dikhao\",\"expect\":{\"text\":\"unused label\"}}\n" +
		"{\"id\":\"two\",\"kind\":\"action\",\"input\":\"theme ko dark kar do\"}\n"
	if err := os.WriteFile(tasks, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	if err := prepareInputs(tasks, &output); err != nil {
		t.Fatal(err)
	}
	decoder := json.NewDecoder(&output)
	var search, action preparedInput
	if err := decoder.Decode(&search); err != nil {
		t.Fatal(err)
	}
	if err := decoder.Decode(&action); err != nil {
		t.Fatal(err)
	}
	if search.ID != "one" || !strings.Contains(search.Input, "tasveeren dikhao\nRoman Urdu") ||
		action.ID != "two" || action.Input != "theme ko dark kar do" {
		t.Fatalf("prepared inputs: %+v; %+v", search, action)
	}
}
