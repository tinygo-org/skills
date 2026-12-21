# Evals

One folder per skill. Each YAML file is one task.

```yaml
skill: <skill name>
prompt: what the user asks the agent
fixture: folder with the starting project, relative to the eval file
checks:
  - run: shell command run in the project after the agent finishes
    expect: pass | fail | empty
```

`expect: empty` means the command must pass and print nothing.

## Run

Run all evals with Claude Code.

```sh
go run ./tools/run-evals
```

Run one file or folder.

```sh
go run ./tools/run-evals evals/tinygo-verify/blink-no-alloc.yaml
```

For each eval the runner copies the fixture and the skills to a temp folder, runs the agent there, then runs the checks. It exits 1 if any check fails. Use `-keep` to keep the temp folder and the agent log. `-timeout` limits each agent run and `-check-timeout` limits each check.

Use `-agent` to test another agent. The command runs with `sh -c` and gets these variables. Checks get them too.

| Variable | Value |
|----------|-------|
| `EVAL_PROMPT` | The eval prompt |
| `EVAL_SKILL` | The skill under test |
| `EVAL_SKILLS` | Path to the copied skills |

Set `-skills-dest` to the folder your agent reads skills from.

```sh
go run ./tools/run-evals -skills-dest .agents/skills -agent 'my-agent run "$EVAL_PROMPT"'
```
