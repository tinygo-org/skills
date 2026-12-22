package main

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"time"
)

// agentInfo is what the agent itself reports about a run.
type agentInfo struct {
	Agent    string `json:"agent,omitempty"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
}

func detectAgent(s *sandbox, log []byte) agentInfo {
	if info, ok := parseClaude(log); ok {
		return info
	}
	if _, err := s.run("test -f .crush/crush.db", 30*time.Second); err != nil {
		return agentInfo{}
	}
	session, err := s.run("crush session last --json 2>/dev/null", 30*time.Second)
	if err != nil {
		return agentInfo{Agent: "crush"}
	}
	info := parseCrush(session)
	if version, err := s.run("crush --version 2>/dev/null", 30*time.Second); err == nil {
		info.Agent = "crush " + strings.TrimPrefix(strings.TrimSpace(string(version)), "crush version ")
	}
	return info
}

// parseClaude reads the output of claude -p --output-format stream-json.
func parseClaude(log []byte) (agentInfo, bool) {
	var info agentInfo
	var requested string
	var models []string
	found := false
	for _, line := range bytes.Split(log, []byte("\n")) {
		var event struct {
			Type              string `json:"type"`
			Subtype           string `json:"subtype"`
			Model             string `json:"model"`
			Version           string `json:"claude_code_version"`
			ServedByAnthropic bool   `json:"served_by_anthropic"`
			ParentToolUseID   string `json:"parent_tool_use_id"`
			Message           struct {
				Model string `json:"model"`
			} `json:"message"`
			ModelUsage map[string]struct {
				Provider string `json:"provider"`
			} `json:"modelUsage"`
		}
		if json.Unmarshal(line, &event) != nil {
			continue
		}
		switch {
		case event.Type == "system" && event.Subtype == "init" && event.Version != "":
			found = true
			info.Agent = "claude-code " + event.Version
			requested = event.Model
			if event.ServedByAnthropic {
				info.Provider = "anthropic"
			}
		case event.Type == "assistant" && event.ParentToolUseID == "":
			models = addModel(models, event.Message.Model)
		case event.Type == "result" && info.Provider == "":
			for _, usage := range event.ModelUsage {
				info.Provider = usage.Provider
			}
		}
	}
	if len(models) == 0 {
		models = addModel(models, requested)
	}
	info.Model = strings.Join(models, ", ")
	return info, found
}

// parseCrush reads the output of crush session last --json.
func parseCrush(session []byte) agentInfo {
	var s struct {
		Messages []struct {
			Role     string `json:"role"`
			Model    string `json:"model"`
			Provider string `json:"provider"`
		} `json:"messages"`
	}
	info := agentInfo{Agent: "crush"}
	if json.Unmarshal(session, &s) != nil {
		return info
	}
	var models []string
	for _, m := range s.Messages {
		if m.Role == "assistant" {
			models = addModel(models, m.Model)
			info.Provider = m.Provider
		}
	}
	info.Model = strings.Join(models, ", ")
	return info
}

func addModel(models []string, model string) []string {
	if model == "" || model == "<synthetic>" || slices.Contains(models, model) {
		return models
	}
	return append(models, model)
}
