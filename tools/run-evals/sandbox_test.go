package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestCrushAgent(t *testing.T) {
	path := t.TempDir() + "/crush.json"
	config := `{"providers":{"kronk":{"models":[{"id":"org/m-Q4/AGENT"}]}}}`
	if err := os.WriteFile(path, []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := crushAgent(path)
	want := `crush run -q -m 'kronk/org/m-Q4/AGENT' "$EVAL_PROMPT"`
	if err != nil || got != want {
		t.Errorf("got %q err=%v, want %q", got, err, want)
	}
}

func TestRunEvalInContainer(t *testing.T) {
	if exec.Command("docker", "image", "inspect", "tinygo-evals").Run() != nil {
		t.Skip("needs the tinygo-evals image")
	}
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	host := t.TempDir()
	t.Setenv("ANTHROPIC_API_KEY", "test-key")
	t.Setenv("OTHER_SECRET", "x")
	tests := []struct {
		name, agent, status string
		checks              []check
	}{
		{"eval checks pass", `echo "$EVAL_PROMPT" > out.txt`, statusPass, evals[0].Checks},
		{"host files are not visible", "true", statusPass, []check{{"ls " + host, "fail"}}},
		{"only the agent gets the key", `test "$ANTHROPIC_API_KEY$OTHER_SECRET" = test-key`, statusPass,
			[]check{{`test -z "$ANTHROPIC_API_KEY"`, "pass"}}},
		{"checks can read the agent log", "echo hello", statusPass, []check{{"grep -qx hello agent.log", "pass"}}},
		{"a timeout stops the agent", "sleep 60", statusTimeout, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := evals[0]
			e.Checks = tt.checks
			cfg := testConfig(tt.agent)
			cfg.image, cfg.network = "tinygo-evals", "none"
			if tt.status == statusTimeout {
				cfg.timeout = time.Second
			}
			var out strings.Builder
			r, err := runEval(e, cfg, &out)
			if r.Status != tt.status {
				t.Errorf("got status=%v err=%v, want %v\n%s", r.Status, err, tt.status, out.String())
			}
		})
	}
}

func TestContainerCheckTimeout(t *testing.T) {
	if exec.Command("docker", "image", "inspect", "tinygo-evals").Run() != nil {
		t.Skip("needs the tinygo-evals image")
	}
	evals, err := loadEvals([]string{"testdata/evals"}, "testdata/skills")
	if err != nil {
		t.Fatal(err)
	}
	cfg := testConfig("echo kept > state.txt")
	cfg.image, cfg.network, cfg.checkTimeout = "tinygo-evals", "none", time.Second
	box, err := newSandbox(t.TempDir(), evals[0], cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer box.close()
	if _, err := box.runAgent(cfg.agent, time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := box.run("sleep 61", time.Second); err == nil {
		t.Fatal("want timeout")
	}
	if out, err := box.run("cat state.txt && ! pgrep -x sleep -a | grep 61", time.Minute); err != nil {
		t.Errorf("container after a timeout: %v\n%s", err, out)
	}
}
