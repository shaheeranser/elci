package main

import (
	"encoding/json"
	"errors"
	"io"

	"github.com/shaheeranser/elci/internal/core"
)

type preparedInput struct {
	ID    string `json:"id"`
	Input string `json:"input"`
}

func prepareInputs(tasksPath string, dst io.Writer) error {
	encoder := json.NewEncoder(dst)
	return readJSONL(tasksPath, func(entry task) error {
		if entry.ID == "" {
			return errors.New("missing task ID")
		}
		return encoder.Encode(preparedInput{
			ID:    entry.ID,
			Input: core.PrepareParserInput(core.Kind(entry.Kind), entry.Input),
		})
	})
}
