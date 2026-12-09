// Command replay_normaliser applies the runtime rules to saved eval predictions.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/shaheeranser/elci/internal/core"
)

type task struct {
	ID            string `json:"id"`
	Kind          string `json:"kind"`
	Input         string `json:"input"`
	ReferenceDate string `json:"reference_date"`
}

func main() {
	tasks := flag.String("tasks", "eval/tasks.seed.jsonl", "JSONL task set")
	predictions := flag.String("predictions", "", "saved predictions JSONL")
	prepare := flag.Bool("prepare-inputs", false, "emit pre-parser inputs by task ID")
	aliases := flag.String("scope-aliases", "", "optional JSON object of confirmed scope aliases")
	reference := flag.String("reference-date", "", "fallback YYYY-MM-DD if the run has no reference date")
	flag.Parse()
	var err error
	switch {
	case *prepare && *predictions != "":
		err = fmt.Errorf("choose either --prepare-inputs or --predictions")
	case *prepare:
		err = prepareInputs(*tasks, os.Stdout)
	default:
		err = replay(*tasks, *predictions, *aliases, *reference, os.Stdout)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "replay normaliser:", err)
		os.Exit(1)
	}
}

func replay(tasksPath, predictionsPath, aliasesPath, fallback string, dst io.Writer) error {
	tasks := make(map[string]task)
	if err := readJSONL(tasksPath, func(entry task) error {
		if entry.ID == "" {
			return fmt.Errorf("missing task ID")
		}
		tasks[entry.ID] = entry
		return nil
	}); err != nil {
		return err
	}

	var scopes map[string]string
	if aliasesPath != "" {
		data, err := os.ReadFile(aliasesPath)
		if err != nil {
			return err
		}
		var aliases map[string]string
		if err := json.Unmarshal(data, &aliases); err != nil {
			return fmt.Errorf("read scope aliases: %w", err)
		}
		scopes, err = core.ScopeAliases(aliases)
		if err != nil {
			return err
		}
	}

	encoder := json.NewEncoder(dst)
	var runDate string
	return readJSONL(predictionsPath, func(row map[string]json.RawMessage) error {
		if row["run"] != nil && row["id"] == nil {
			if err := readString(row["reference_date"], &runDate); err != nil {
				return err
			}
			return encoder.Encode(row)
		}
		var id string
		if err := readString(row["id"], &id); err != nil {
			return err
		}
		entry, ok := tasks[id]
		if !ok {
			return fmt.Errorf("unknown task ID %q", id)
		}
		var predictionDate string
		if err := readString(row["reference_date"], &predictionDate); err != nil {
			return err
		}
		var today time.Time
		for _, value := range []string{entry.ReferenceDate, predictionDate, runDate, fallback} {
			if value == "" {
				continue
			}
			var err error
			today, err = time.Parse(time.DateOnly, value)
			if err != nil {
				return err
			}
			break
		}
		if parsed := row["parsed"]; parsed != nil {
			fixed, err := core.NormalizePrediction(entry.Kind, entry.Input, parsed, today, scopes)
			if err == nil {
				row["parsed"] = fixed
			}
		}
		return encoder.Encode(row)
	})
}

func readString(raw json.RawMessage, dst *string) error {
	if raw == nil {
		return nil
	}
	return json.Unmarshal(raw, dst)
}

func readJSONL[T any](path string, use func(T) error) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	lines := bufio.NewScanner(file)
	lines.Buffer(make([]byte, 4096), 8<<20)
	for number := 1; lines.Scan(); number++ {
		if len(lines.Bytes()) == 0 {
			continue
		}
		var value T
		if err := json.Unmarshal(lines.Bytes(), &value); err != nil {
			return fmt.Errorf("%s:%d: %w", path, number, err)
		}
		if err := use(value); err != nil {
			return fmt.Errorf("%s:%d: %w", path, number, err)
		}
	}
	return lines.Err()
}
