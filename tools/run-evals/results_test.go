package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseClaude(t *testing.T) {
	const start = `{"type":"system","subtype":"init","model":"opus","claude_code_version":"2.1.355","served_by_anthropic":true}
a line from stderr
`
	const messages = `{"type":"assistant","message":{"model":"claude-opus-5-6"},"parent_tool_use_id":null}
{"type":"assistant","message":{"model":"claude-haiku-5-5"},"parent_tool_use_id":"toolu_1"}
{"type":"assistant","message":{"model":"<synthetic>"}}
`
	tests := []struct {
		name, log, model string
	}{
		{"served model", start + messages, "claude-opus-5-6"},
		{"stopped before a reply", start, "opus"},
	}
	for _, tt := range tests {
		got, ok := parseClaude([]byte(tt.log))
		want := agentInfo{Agent: "claude-code 2.1.355", Provider: "anthropic", Model: tt.model}
		if !ok || got != want {
			t.Errorf("%s: got %+v ok=%v, want %+v", tt.name, got, ok, want)
		}
	}
	if _, ok := parseClaude([]byte("plain text")); ok {
		t.Error("plain text parsed as Claude output")
	}
}

func TestParseCrush(t *testing.T) {
	got := parseCrush([]byte(`{"messages":[{"role":"user"},{"role":"assistant","model":"org/m-Q4/AGENT","provider":"kronk"}]}`))
	want := agentInfo{Agent: "crush", Provider: "kronk", Model: "org/m-Q4/AGENT"}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestResultsReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "results.jsonl")
	info := agentInfo{Provider: "kronk", Model: "m1"}
	day := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	for i, r := range []result{
		{Eval: "demo/a", Status: statusPass, Seconds: 60, agentInfo: info},
		{Eval: "demo/a", Status: statusPass, Seconds: 100, agentInfo: info},
		{Eval: "demo/a", Status: statusTimeout, Seconds: 900, agentInfo: info},
		{Eval: "demo/a", Status: statusError, Seconds: 1},
	} {
		r.Time = day.AddDate(0, 0, i)
		if err := appendResult(path, r); err != nil {
			t.Fatal(err)
		}
	}
	if err := updateMarkdown(path); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(filepath.Join(filepath.Dir(path), "results.md"))
	if err != nil {
		t.Fatal(err)
	}
	report := strings.Join(strings.Fields(string(out)), " ")
	for _, want := range []string{
		"| demo/a | m1 | kronk | - | timeout | 15m0s | - | - | 2026-12-24 |",
		"| demo/a | m1 | kronk | - | 2/3 | 1 | 0 | 1m20s | - |",
		"| demo/a | unknown | - | - | 0/1 | 0 | 1 | - | - |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in report:\n%s", want, out)
		}
	}
}

func TestFastEnough(t *testing.T) {
	results := []result{
		{Eval: "demo/a", Status: statusPass, Seconds: 20, agentInfo: agentInfo{Model: "claude-opus-5-6"}},
		{Eval: "demo/a", Status: statusPass, Seconds: 100, agentInfo: agentInfo{Model: "m1"}},
		{Eval: "demo/a", Status: statusPass, Seconds: 150, agentInfo: agentInfo{Model: "m2"}},
		{Eval: "demo/a", Status: statusTimeout, Seconds: 200, agentInfo: agentInfo{Model: "m3"}},
	}
	var out strings.Builder
	if err := writeReport(&out, results); err != nil {
		t.Fatal(err)
	}
	report := strings.Join(strings.Fields(out.String()), " ")
	for _, want := range []string{
		"| demo/a | claude-opus-5-6 | - | - | 1/1 | 0 | 0 | 20s | - |",
		"| demo/a | m1 | - | - | 1/1 | 0 | 0 | 1m40s | yes, 5.0x |",
		"| demo/a | m2 | - | - | 1/1 | 0 | 0 | 2m30s | no, 7.5x |",
		"| demo/a | m3 | - | - | 0/1 | 1 | 0 | - | - |",
	} {
		if !strings.Contains(report, want) {
			t.Errorf("missing %q in report:\n%s", want, out.String())
		}
	}
}

func TestClaudeLimit(t *testing.T) {
	claude := agentInfo{Model: "claude-opus-5-6"}
	results := []result{
		{Eval: "demo/a", Status: statusPass, Seconds: 20, agentInfo: claude},
		{Eval: "demo/a", Status: statusPass, Seconds: 40, agentInfo: claude},
		{Eval: "demo/a", Status: statusTimeout, Seconds: 900, agentInfo: claude},
		{Eval: "demo/a", Status: statusPass, Seconds: 500, agentInfo: agentInfo{Model: "m1"}},
	}
	if got := claudeLimit(results, "demo/a", 10); got != 5*time.Minute {
		t.Errorf("got %v, want 5m", got)
	}
	if got := claudeLimit(results, "demo/b", 10); got != 0 {
		t.Errorf("got %v for an eval without Claude results, want 0", got)
	}
}
