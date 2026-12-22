package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

// crushAgent returns the command that runs the model in a Crush config.
func crushAgent(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	var cfg struct {
		Providers map[string]struct {
			Models []struct {
				ID string `json:"id"`
			} `json:"models"`
		} `json:"providers"`
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	var models []string
	for provider, p := range cfg.Providers {
		for _, m := range p.Models {
			models = append(models, provider+"/"+m.ID)
		}
	}
	if len(models) != 1 {
		return "", fmt.Errorf("%s: want 1 model, got %d", path, len(models))
	}
	model := strings.ReplaceAll(models[0], "'", `'\''`)
	return `crush run -q -m '` + model + `' "$EVAL_PROMPT"`, nil
}
