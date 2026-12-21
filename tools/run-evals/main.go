package main

import (
	"flag"
	"fmt"
	"os"
	"time"
)

const defaultAgent = `claude -p "$EVAL_PROMPT" --permission-mode acceptEdits --allowedTools "Bash(go *)" "Bash(gofmt *)" "Bash(tinygo *)"`

func main() {
	var cfg config
	flag.StringVar(&cfg.agent, "agent", defaultAgent, "agent command, run with sh -c")
	flag.StringVar(&cfg.skills, "skills", "skills", "skills directory")
	flag.StringVar(&cfg.skillsDest, "skills-dest", ".claude/skills", "where to copy the skills in the work directory")
	flag.DurationVar(&cfg.timeout, "timeout", 15*time.Minute, "time limit for one agent run")
	flag.DurationVar(&cfg.checkTimeout, "check-timeout", 5*time.Minute, "time limit for one check")
	flag.BoolVar(&cfg.keep, "keep", false, "keep work directories")
	flag.Parse()

	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"evals"}
	}
	evals, err := loadEvals(paths, cfg.skills)
	if err != nil {
		fmt.Fprintln(os.Stderr, "run-evals:", err)
		os.Exit(2)
	}

	failed := 0
	for _, e := range evals {
		ok, err := runEval(e, cfg, os.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stdout, "ERROR %s: %v\n", e.path, err)
		}
		if !ok || err != nil {
			failed++
		}
	}
	fmt.Printf("%d of %d evals passed\n", len(evals)-failed, len(evals))
	if failed > 0 {
		os.Exit(1)
	}
}
