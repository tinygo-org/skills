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
	ok, err := runEval(evals[0], cfg, io.Discard)
	if err != nil || !ok {
		t.Fatalf("got ok=%v err=%v, want pass", ok, err)
	}
}

func TestRunEvalFails(t *testing.T) {
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	var out strings.Builder
	ok, err := runEval(evals[0], testConfig("true"), &out)
	if err != nil || ok {
		t.Fatalf("got ok=%v err=%v, want check failure", ok, err)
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
	if _, err := runEval(evals[0], testConfig("exit 3"), io.Discard); err == nil {
		t.Fatal("want agent error")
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
	if _, err := runEval(evals[0], cfg, io.Discard); err == nil {
		t.Fatal("want timeout error")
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
	ok, err := runEval(e, cfg, io.Discard)
	if err != nil || ok {
		t.Fatalf("got ok=%v err=%v, want check failure", ok, err)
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
