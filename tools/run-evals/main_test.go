package main

import (
	"fmt"
	"io"
	"strings"
	"testing"
	"time"
)

func testConfig(agent string) config {
	return config{
		agent:        agent,
		skills:       "testdata/skills",
		skillsDest:   ".claude/skills",
		timeout:      time.Minute,
		checkTimeout: time.Minute,
	}
}

func TestRunEvalPasses(t *testing.T) {
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	if len(evals) != 1 {
		t.Fatalf("got %d evals, want 1", len(evals))
	}
	cfg := testConfig(`test "$EVAL_SKILL" = demo && echo "$EVAL_PROMPT" > out.txt`)
	r, err := runEval(evals[0], cfg, io.Discard)
	if err != nil || r.Status != statusPass {
		t.Fatalf("got status=%v err=%v, want pass", r.Status, err)
	}
	if r.Eval != "demo/checks" {
		t.Errorf("got eval %q, want demo/checks", r.Eval)
	}
}

func TestRunEvalFails(t *testing.T) {
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	r, err := runEval(evals[0], testConfig("true"), &out)
	if err != nil || r.Status != statusFail {
		t.Fatalf("got status=%v err=%v, want check failure", r.Status, err)
	}
	if !strings.Contains(out.String(), "FAIL  test -f out.txt") {
		t.Errorf("missing failed check in output:\n%s", out.String())
	}
}

func TestRunEvalAgentError(t *testing.T) {
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	r, err := runEval(evals[0], testConfig("exit 3"), io.Discard)
	if err == nil || r.Status != statusError {
		t.Fatalf("got status=%v err=%v, want agent error", r.Status, err)
	}
}

func TestRunEvalAgentTimeoutKillsChildren(t *testing.T) {
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig("true && sleep 15")
	cfg.timeout = 500 * time.Millisecond
	start := time.Now()
	r, err := runEval(evals[0], cfg, io.Discard)
	if err == nil || r.Status != statusTimeout {
		t.Fatalf("got status=%v err=%v, want timeout", r.Status, err)
	}
	if r.Seconds < 0.5 {
		t.Errorf("got %v seconds, want at least 0.5", r.Seconds)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("took %v, want the timeout to stop the agent", d)
	}
}

func TestRunEvalCheckTimeout(t *testing.T) {
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	e := evals[0]
	e.Checks = []check{{Run: "true && sleep 15", Expect: "fail"}}
	cfg := testConfig("true")
	cfg.checkTimeout = 500 * time.Millisecond
	start := time.Now()
	r, err := runEval(e, cfg, io.Discard)
	if err != nil || r.Status != statusFail {
		t.Fatalf("got status=%v err=%v, want check failure", r.Status, err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("took %v, want the timeout to stop the check", d)
	}
}

func TestLoadSkipsNonEvalYAML(t *testing.T) {
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range evals {
		if strings.Contains(e.path, "agents") {
			t.Errorf("loaded %s as an eval", e.path)
		}
	}
}

func TestLoadBadExpect(t *testing.T) {
	_, err := loadEvals([]string{"testdata/bad"}, "testdata/skills")
	if err == nil || !strings.Contains(err.Error(), "expect must be") {
		t.Fatalf("got %v, want expect error", err)
	}
}

func TestCheckPassed(t *testing.T) {
	errFail := io.EOF
	errTimedOut := fmt.Errorf("%w after 1s: signal: killed", errTimeout)
	tests := []struct {
		expect string
		err    error
		output string
		want   bool
	}{
		{"pass", nil, "x", true},
		{"pass", errFail, "", false},
		{"fail", errFail, "", true},
		{"fail", nil, "", false},
		{"empty", nil, "", true},
		{"empty", nil, "x", false},
		{"empty", errFail, "", false},
		{"fail", errTimedOut, "", false},
		{"pass", errTimedOut, "", false},
	}
	for _, tt := range tests {
		if got := checkPassed(tt.expect, tt.err, []byte(tt.output)); got != tt.want {
			t.Errorf("checkPassed(%q, %v, %q) = %v, want %v", tt.expect, tt.err, tt.output, got, tt.want)
		}
	}
}
