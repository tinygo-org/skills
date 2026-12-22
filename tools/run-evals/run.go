package main

import (
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type config struct {
	agent        string
	skills       string
	skillsDest   string
	timeout      time.Duration
	checkTimeout time.Duration
	keep         bool
	model        string
	image        string
	network      string
	crush        string
}

type check struct {
	Run    string `yaml:"run"`
	Expect string `yaml:"expect"`
}

type eval struct {
	Skill   string  `yaml:"skill"`
	Prompt  string  `yaml:"prompt"`
	Fixture string  `yaml:"fixture"`
	Checks  []check `yaml:"checks"`

	path string
}

func loadEvals(paths []string, skills string) ([]eval, error) {
	var files []string
	for _, p := range paths {
		err := filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.IsDir() && d.Name() == "fixtures" {
				return filepath.SkipDir
			}
			if d.IsDir() || !(strings.HasSuffix(path, ".yaml") || strings.HasSuffix(path, ".yml")) {
				return nil
			}
			// Evals live in a folder named after their skill. Other YAML is not an eval.
			if path == p || isSkill(skills, filepath.Base(filepath.Dir(path))) {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	sort.Strings(files)

	var evals []eval
	for _, f := range files {
		e, err := loadEval(f, skills)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", f, err)
		}
		evals = append(evals, e)
	}
	return evals, nil
}

func loadEval(path, skills string) (eval, error) {
	var e eval
	data, err := os.ReadFile(path)
	if err != nil {
		return e, err
	}
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&e); err != nil {
		return e, err
	}
	e.path = path

	if e.Skill == "" || e.Prompt == "" || len(e.Checks) == 0 {
		return e, fmt.Errorf("skill, prompt, and checks are required")
	}
	if dir := filepath.Base(filepath.Dir(path)); dir != e.Skill {
		return e, fmt.Errorf("skill %q does not match folder %q", e.Skill, dir)
	}
	if !isSkill(skills, e.Skill) {
		return e, fmt.Errorf("unknown skill %q", e.Skill)
	}
	if e.Fixture != "" {
		e.Fixture = filepath.Join(filepath.Dir(path), e.Fixture)
		if _, err := os.Stat(e.Fixture); err != nil {
			return e, fmt.Errorf("fixture: %w", err)
		}
	}
	for _, c := range e.Checks {
		switch c.Expect {
		case "pass", "fail", "empty":
		default:
			return e, fmt.Errorf("check %q: expect must be pass, fail, or empty", c.Run)
		}
	}
	return e, nil
}

func (e eval) name() string {
	base := filepath.Base(e.path)
	return e.Skill + "/" + strings.TrimSuffix(base, filepath.Ext(base))
}

func isSkill(skills, name string) bool {
	_, err := os.Stat(filepath.Join(skills, name, "SKILL.md"))
	return err == nil
}

func runEval(e eval, cfg config, out io.Writer) (r result, err error) {
	r = result{Time: time.Now().UTC().Truncate(time.Second), Eval: e.name(), Status: statusError}
	work, err := os.MkdirTemp("", "eval-")
	if err != nil {
		return r, err
	}
	if cfg.keep {
		fmt.Fprintf(out, "work dir %s\n", work)
	} else {
		defer os.RemoveAll(work)
	}

	if e.Fixture != "" {
		if err := os.CopyFS(work, os.DirFS(e.Fixture)); err != nil {
			return r, err
		}
	}
	skillsDir := filepath.Join(work, cfg.skillsDest)
	if err := os.MkdirAll(skillsDir, 0o755); err != nil {
		return r, err
	}
	if err := os.CopyFS(skillsDir, os.DirFS(cfg.skills)); err != nil {
		return r, err
	}

	if cfg.crush != "" {
		data, err := os.ReadFile(cfg.crush)
		if err != nil {
			return r, err
		}
		if err := os.WriteFile(filepath.Join(work, ".crush.json"), data, 0o644); err != nil {
			return r, err
		}
	}
	box, err := newSandbox(work, e, cfg)
	if err != nil {
		return r, err
	}
	defer func() {
		if cfg.keep {
			err = errors.Join(err, box.copyOut())
		}
		err = errors.Join(err, box.close())
	}()

	fmt.Fprintf(out, "RUN   %s\n", e.path)
	start := time.Now()
	log, runErr := box.runAgent(cfg.agent, cfg.timeout)
	r.Seconds = math.Round(time.Since(start).Seconds()*10) / 10
	r.agentInfo = detectAgent(box, log)
	if r.Model == "" {
		r.Model = cfg.model
	}
	fmt.Fprintf(out, "AGENT %s, model %s, %s\n", cmp.Or(r.Agent, "unknown"), cmp.Or(r.Model, "unknown"), formatSeconds(r.Seconds))
	if cfg.keep {
		if err := os.WriteFile(filepath.Join(work, "agent.log"), log, 0o644); err != nil {
			return r, err
		}
	}
	if errors.Is(runErr, errTimeout) {
		r.Status = statusTimeout
	}
	if runErr != nil {
		return r, fmt.Errorf("agent: %w", runErr)
	}

	r.Status = statusPass
	for _, c := range e.Checks {
		output, runErr := box.run(c.Run, cfg.checkTimeout)
		if checkPassed(c.Expect, runErr, output) {
			fmt.Fprintf(out, "PASS  %s\n", c.Run)
			continue
		}
		r.Status = statusFail
		fmt.Fprintf(out, "FAIL  %s (expect %s)\n", c.Run, c.Expect)
		if len(output) > 0 {
			fmt.Fprintf(out, "%s\n", bytes.TrimSpace(output))
		}
	}
	return r, nil
}

// runCommand runs args in its own process group so a timeout also kills
// any children that would otherwise keep the output pipes open.
func runCommand(args []string, dir string, env []string, timeout time.Duration) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.Dir = dir
	cmd.Env = env
	setProcessGroup(cmd)
	cmd.WaitDelay = 5 * time.Second
	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output
	err := cmd.Run()
	if err != nil && ctx.Err() != nil {
		err = fmt.Errorf("%w after %v: %v", errTimeout, timeout, err)
	}
	return output.Bytes(), err
}

var errTimeout = errors.New("timed out")

func checkPassed(expect string, err error, output []byte) bool {
	if errors.Is(err, errTimeout) {
		return false
	}
	switch expect {
	case "pass":
		return err == nil
	case "fail":
		return err != nil
	case "empty":
		return err == nil && len(bytes.TrimSpace(output)) == 0
	}
	return false
}
