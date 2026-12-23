package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// agentSecrets are passed to the agent, but not to the checks.
var agentSecrets = []string{"ANTHROPIC_API_KEY", "CLAUDE_CODE_OAUTH_TOKEN"}

// containerWork is the work directory in the image from evals/Dockerfile.
const containerWork = "/work"

// sandbox runs the commands of one eval, in a container unless the image is empty.
type sandbox struct {
	work      string
	env       []string
	container string
}

func newSandbox(work string, e eval, cfg config) (*sandbox, error) {
	s := &sandbox{work: work}
	root := work
	if cfg.image != "" {
		root = containerWork
	}
	s.env = []string{
		"EVAL_PROMPT=" + e.Prompt,
		"EVAL_SKILL=" + e.Skill,
		"EVAL_SKILLS=" + filepath.Join(root, cfg.skillsDest),
	}
	if cfg.image == "" {
		return s, nil
	}

	// The container removes itself after this if the runner is stopped.
	life := cfg.timeout + time.Duration(len(e.Checks))*cfg.checkTimeout + 10*time.Minute
	name := filepath.Base(work)
	if err := docker("run", "-d", "--rm", "--init", "--pull", "never", "--name", name,
		"--network", cfg.network, "--security-opt", "no-new-privileges",
		cfg.image, "sleep", fmt.Sprint(int(life.Seconds()))); err != nil {
		return nil, fmt.Errorf("start container, see evals/README.md to build the image: %w", err)
	}
	s.container = name
	err := docker("cp", work+"/.", name+":"+containerWork)
	if err == nil {
		err = docker("exec", "-u", "root", name, "chown", "-R", "tinygo:tinygo", containerWork)
	}
	if err != nil {
		return nil, errors.Join(err, s.close())
	}
	return s, nil
}

func (s *sandbox) runAgent(command string, timeout time.Duration) ([]byte, error) {
	return s.exec(command, timeout, agentSecrets)
}

func (s *sandbox) run(command string, timeout time.Duration) ([]byte, error) {
	return s.exec(command, timeout, nil)
}

func (s *sandbox) exec(command string, timeout time.Duration, secrets []string) ([]byte, error) {
	if s.container == "" {
		return runCommand([]string{"sh", "-c", command}, s.work, append(os.Environ(), s.env...), timeout)
	}
	args := []string{"docker", "exec", "-w", containerWork}
	for _, v := range s.env {
		args = append(args, "-e", v)
	}
	for _, name := range secrets {
		if os.Getenv(name) != "" {
			args = append(args, "-e", name)
		}
	}
	args = append(args, s.container, "sh", "-c", command)
	output, err := runCommand(args, "", os.Environ(), timeout)
	if errors.Is(err, errTimeout) {
		// Stopping docker exec does not stop the command in the container.
		err = errors.Join(err, docker("restart", "-t", "0", s.container))
	}
	return output, err
}

func (s *sandbox) addFile(name string, data []byte) error {
	path := filepath.Join(s.work, name)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return err
	}
	if s.container == "" {
		return nil
	}
	return docker("cp", path, s.container+":"+containerWork+"/"+name)
}

// copyOut saves the work directory from the container.
func (s *sandbox) copyOut() error {
	if s.container == "" {
		return nil
	}
	return docker("cp", s.container+":"+containerWork+"/.", s.work)
}

func (s *sandbox) close() error {
	if s.container == "" {
		return nil
	}
	return docker("rm", "-f", s.container)
}

func docker(args ...string) error {
	output, err := exec.Command("docker", args...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("docker %s: %w: %s", args[0], err, strings.TrimSpace(string(output)))
	}
	return nil
}
