package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"
)

const defaultAgent = `claude -p "$EVAL_PROMPT" --output-format stream-json --verbose --permission-mode acceptEdits --allowedTools "Bash(go *)" "Bash(gofmt *)" "Bash(tinygo *)" "Bash(gdb *)" "Bash(pprof *)" "WebFetch(domain:tinygo.org)"`

func main() {
	var cfg config
	flag.StringVar(&cfg.agent, "agent", defaultAgent, "agent command, run with sh -c")
	flag.StringVar(&cfg.skills, "skills", "skills", "skills directory")
	flag.StringVar(&cfg.skillsDest, "skills-dest", ".claude/skills", "where to copy the skills in the work directory")
	flag.DurationVar(&cfg.timeout, "timeout", 15*time.Minute, "time limit for one agent run")
	flag.DurationVar(&cfg.checkTimeout, "check-timeout", 5*time.Minute, "time limit for one check")
	flag.BoolVar(&cfg.keep, "keep", false, "keep work directories")
	flag.StringVar(&cfg.model, "model", "", "model name to record if the agent does not report one")
	flag.StringVar(&cfg.image, "image", "tinygo-evals", "container image to run each eval in, empty to run on this machine")
	flag.StringVar(&cfg.network, "network", "bridge", "container network, use host to reach a model server on localhost")
	flag.StringVar(&cfg.crush, "crush", "", "Crush config to run instead of -agent, it must have one model")
	maxTimes := flag.Float64("max-times-claude", 10, "with -crush, limit each eval to this many times the median Claude pass time, 0 to turn off")
	results := flag.String("results", "evals/results.jsonl", "file to add results to, empty to turn off")
	host := flag.String("host", "", "public label for the machine that runs the model, like m4-pro-48gb")
	report := flag.Bool("report", false, "print a summary of the results file and exit")
	flag.Parse()

	if *report {
		all, err := readResults(*results)
		if err == nil {
			err = writeReport(os.Stdout, all)
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "run-evals:", err)
			os.Exit(2)
		}
		return
	}

	if cfg.crush != "" {
		agent, err := crushAgent(cfg.crush)
		if err != nil {
			fmt.Fprintln(os.Stderr, "run-evals:", err)
			os.Exit(2)
		}
		cfg.agent = agent
	}

	paths := flag.Args()
	if len(paths) == 0 {
		paths = []string{"evals"}
	}
	evals, err := loadEvals(paths, cfg.skills)
	if err != nil {
		fmt.Fprintln(os.Stderr, "run-evals:", err)
		os.Exit(2)
	}

	var past []result
	if *results != "" {
		past, err = readResults(*results)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			fmt.Fprintln(os.Stderr, "run-evals:", err)
			os.Exit(2)
		}
	}
	commit := skillsCommit(cfg.skills)
	failed := 0
	for _, e := range evals {
		cfg := cfg
		if cfg.crush != "" && *maxTimes > 0 {
			limit := claudeLimit(past, e.name(), *maxTimes)
			if limit == 0 {
				fmt.Printf("LIMIT %v, no Claude result for %s\n", cfg.timeout, e.name())
			} else {
				cfg.timeout = min(cfg.timeout, limit)
				fmt.Printf("LIMIT %v\n", cfg.timeout)
			}
		}
		r, err := runEval(e, cfg, os.Stdout)
		if err != nil {
			fmt.Fprintf(os.Stdout, "ERROR %s: %v\n", e.path, err)
		}
		if r.Status != statusPass {
			failed++
		}
		if *results != "" {
			r.Host, r.Commit = *host, commit
			err := appendResult(*results, r)
			if err == nil {
				err = updateMarkdown(*results)
			}
			if err != nil {
				fmt.Fprintln(os.Stderr, "run-evals:", err)
				os.Exit(2)
			}
		}
	}
	fmt.Printf("%d of %d evals passed\n", len(evals)-failed, len(evals))
	if failed > 0 {
		os.Exit(1)
	}
}
