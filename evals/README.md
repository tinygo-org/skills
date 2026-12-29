# Evals

## Models

These models work with the evals. See [results.md](results.md) for the times and pass counts.

| Model | Runs on | Status |
|---|---|---|
| Claude Sonnet 5.6 | Anthropic, with Claude Code | Passes all evals. |
| Qwen4 35B A3B, Q4_K_XL | 48 GB Mac, with Kronk and Crush | Passes all evals. The fastest local model here, so start with it. |
| NemoChonk Nano 95B A7B Preview, IQ2_S | 48 GB Mac, with Kronk and Crush | Passes all evals. About half as fast as Qwen4. |
| Inkling 2 Mini, Q8_K_XL | 48 GB Mac, with Kronk and Crush | Passes all evals. About half as fast as Qwen4. |
| Muse Glimmer 1.5 30B, UD-Q4_K_XL | 48 GB Mac, with Kronk and Crush | Passes most evals, but slow. Not tested on the current image. |
| Ornith 1.5 35B A3B, Q4_K_M | 48 GB Mac, with Kronk and Crush | Passes most evals. Sometimes misses `capture-block`. |

Qwen3.8 27B and Ornith 1.5 9B have configs in [crush/](crush/), but no saved results yet.

To set up a local model, see [Running A Local Model Server](#running-a-local-model-server).

## Add an eval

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

Checks can read what the agent printed in `agent.log`. For Claude Code that includes its thinking and tool results.

Each fixture has an `AGENTS.md` that lists the skills, like the projects made with `tinygo-new-project`. Results from before this was added are not directly comparable.

## Run

Each eval runs in its own container. The image has TinyGo, QEMU, Claude Code, and Crush. The versions are set in [Dockerfile](Dockerfile). You need [Docker](https://docs.docker.com/get-started/get-docker/). Build the image from the repo root, and again when the Dockerfile changes.

```sh
docker build -t tinygo-evals evals
```

Claude Code needs a token in the container. Create one and copy it, or set `ANTHROPIC_API_KEY` instead.

```sh
claude setup-token
export CLAUDE_CODE_OAUTH_TOKEN=<token>
```

Run all evals with Claude Code.

```sh
go run ./tools/run-evals
```

Run one file or folder.

```sh
go run ./tools/run-evals evals/tinygo-verify/blink-no-alloc.yaml
```

Run the evals for the contributor skills. They live in `contributing/`, so they need the `-skills` flag.

```sh
go run ./tools/run-evals -skills contributing evals/tinygo-contributing
```

Claude is very quick on these, so its [time limit](#time-limits) is too short for local models. Add `-max-times-claude 0` when you run them with `-crush`.

For each eval the runner copies the fixture and the skills into a new container, runs the agent there, then runs the checks. It exits 1 if any check fails. Use `-keep` to copy the work folder and the agent log to a temp folder on this machine. `-timeout` limits each agent run and `-check-timeout` limits each check.

### Isolation

The container cannot see your files, your other projects, or the other evals. No folders are mounted. Of your environment, the agent only gets `ANTHROPIC_API_KEY` and `CLAUDE_CODE_OAUTH_TOKEN`. The checks do not get them.

The container still has network access, because agents and Go modules need it. `-network host` also lets the agent reach servers on this machine.

Use `-image ""` to run on this machine without a container. The agent can then read all of your files.

### Time limits

`-timeout` limits each agent run. With `-crush`, the limit is also no more than 10 times the median time Claude took to pass the same eval, from `evals/results.jsonl`. Run the evals with Claude first, or only `-timeout` applies. Use `-max-times-claude` to change the 10, or set it to 0 to turn it off.

## Results

Each run adds one line per eval to `evals/results.jsonl`. It has the status, the agent time in seconds, the agent version, the provider, the model, and the commit of the skills. The time does not include the checks. Use `-results ""` to turn this off.

It also updates `evals/results.md`, with the latest result for each eval and model, then the pass count and median pass time of all runs. "Fast enough" compares that time with the median time Claude took to pass. It is `yes` up to 5 times, and `-` if Claude or the model has no pass. It does not change the pass count. Commit both files to publish the results.

Print the same report without running the evals.

```sh
go run ./tools/run-evals -report
```

The runner reads the model from the agent, so it records the version that did the work. This works for Crush and for Claude Code with `--output-format stream-json --verbose`. For other agents, set `-model`.

Use `-host` to label the machine that runs a local model, like `-host m4-pro-48gb`. The label is saved in the results, so do not use a private host name.

The first run of a local model includes the time to load it. Run each model several times before you compare them.

## Other agents

Use `-agent` to test another agent. The command runs with `sh -c` and gets these variables. Checks get them too.

| Variable | Value |
|----------|-------|
| `EVAL_PROMPT` | The eval prompt |
| `EVAL_SKILL` | The skill under test |
| `EVAL_SKILLS` | Path to the copied skills |

Set `-skills-dest` to the folder your agent reads skills from. Add the agent to the Dockerfile, or use `-image ""` to run it on this machine.

```sh
go run ./tools/run-evals -skills-dest .agents/skills -agent 'my-agent run "$EVAL_PROMPT"'
```

## Running A Local Model Server

You can run the evals with a local model. These steps use the [Kronk](https://github.com/ardanlabs/kronk) model server and the `bartowski/Ornith-1.5-9B-GGUF:Q4_K_M` model.

Install Kronk. It needs Go 1.27.0 or later.

```sh
go install github.com/ardanlabs/kronk/cmd/kronk@latest
kronk --version
```

Install the llama.cpp libraries. Kronk picks CUDA, Vulkan, or CPU. Set `KRONK_PROCESSOR` to choose one. CUDA needs the CUDA runtime on the host.

```sh
kronk libs --local
kronk libs --local --list-installs
```

Pull the model. It downloads about 7 GB, the 5.9 GB model and a 918 MB vision projector.

```sh
kronk model pull bartowski/Ornith-1.5-9B-GGUF:Q4_K_M --local
```

If that does not find the file, name it directly.

```sh
kronk model pull bartowski/Ornith-1.5-9B-GGUF/Ornith-1.5-9B-Q4_K_M.gguf --local
```

Kronk serves this model with a 16K context window by default. Crush needs more than that for its system prompt alone. Add an agent profile under `models:` in `~/.kronk/models/model_config.yaml`. These settings fit a GPU with 8 GB of memory. They keep the vision projector on the CPU and use an 8 bit KV cache.

```yaml
  bartowski/Ornith-1.5-9B-Q4_K_M/AGENT:
    context-window: 98304
    proj-on-cpu: true
    cache-type-k: q8_0
    cache-type-v: q8_0
    sampling-parameters:
      max_tokens: 8192
      temperature: 1
      top_k: 20
      top_p: 0.95
```

Let Kronk use all of the GPU memory by replacing `kms: {}` in the same file.

```yaml
kms:
  pool:
    budget-percent: 100
```

If the model does not fit, Kronk reports how much memory it needs. Lower `context-window` until it loads.

Start the server. It listens on port 11435.

```sh
kronk server start --api-host=127.0.0.1:11435 -d
curl --fail http://localhost:11435/v1/liveness
```

[Build the eval image](#run). It includes the [Crush](https://github.com/charmbracelet/crush) agent. Then run the evals from the repo root. `-crush` copies the config into the container and runs the model in it. `-network host` lets the container reach Kronk.

```sh
go run ./tools/run-evals -keep -timeout 30m -network host -crush evals/crush/kronk-ornith-9b-laptop.json
```

The Crush configs allow file edits and the `bash` tool without asking, so use them with the container. Crush still blocks commands it marks as dangerous. They also turn off Crush metrics, web tools, and commit attribution.

Stop the server when you are done.

```sh
kronk server stop
```

If runs are slow or fail, check `kronk server logs`.

### Server on macOS, Crush on Ubuntu

You can run Kronk on a Mac with more memory and run the agent on an Ubuntu machine. The agent here is [Crush](https://github.com/charmbracelet/crush). The Crush configs are in [crush/](crush/).

On the Mac, install Kronk and its libraries. Kronk uses the Mac GPU through Metal.

```sh
brew install ardanlabs/kronk/kronk
kronk libs --local
```

Pull one or more models.

```sh
kronk model pull bartowski/Ornith-1.5-35B-A3B-GGUF:Q4_K_M --local
kronk model pull unsloth/Qwen3.8-27B-GGUF/Qwen3.8-27B-UD-Q6_K.gguf --local
kronk model pull bartowski/Ornith-1.5-9B-GGUF:Q4_K_M --local
kronk model pull unsloth/Qwen4-35B-A3B-UD-Q4_K_XL --local
kronk model pull unsloth/Inkling-2-Mini-UD-Q8_K_XL --local
kronk model pull unsloth/Muse-Glimmer-1.5-30B-GGUF/Muse-Glimmer-1.5-30B-UD-Q4_K_XL.gguf --local
```

NemoChonk also needs its draft model and the smaller vision projector.

```sh
R=https://huggingface.co/ISTA-DASLab/NemoChonk-Nano-95B-A7B-Preview-GSQ-RCO-GGUF/resolve/main
kronk model pull ISTA-DASLab/NemoChonk-Nano-95B-A7B-Preview-GSQ-RCO-GGUF/NemoChonk-Nano-95B-A7B-Preview-GSQ-RCO-IQ2_S.gguf --local \
  --proj $R/mmproj-NemoChonk-Nano-95B-A7B-Preview-Q8_0.gguf \
  --draft-method mtp \
  --draft $R/mtp-NemoChonk-Nano-95B-A7B-Preview-MXFP4.gguf
```

Ornith 35B and Qwen3.8 27B are each about a 22 GB download. Inkling 2 Mini is about 25 GB. NemoChonk is about 40 GB in total. Qwen4 is 37 GB, but 11.5 GB of that is a lookup table that Kronk reads from disk. Check the model IDs with `kronk model list --local`. They must match the IDs in the Crush configs, without the `/AGENT` suffix.

Copy [crush/mac-model-config.yaml](crush/mac-model-config.yaml) to the Mac. It sets the context window and reasoning settings for each model. If `~/.kronk/models/model_config.yaml` does not exist yet, use the file as is.

```sh
mkdir -p ~/.kronk/models
cp mac-model-config.yaml ~/.kronk/models/model_config.yaml
```

If the file already exists, copy only the entries under `models:` into it. Kronk needs `version: 2` at the top, or it fails with `unsupported version 0`. macOS lets the GPU use about 75% of memory, so a 48 GB Mac fits models up to about 36 GB. Load one model at a time.

Qwen4 needs Kronk 1.33.4 or later, and Muse Glimmer needs 1.33.5. If you have an older Kronk, stop the server and update Kronk and its libraries.

```sh
kronk server stop
brew upgrade ardanlabs/kronk/kronk
kronk libs --local
kronk libs --local --list-installs
```

Inkling 2 Mini and NemoChonk need more GPU memory than macOS allows by default. Without this Inkling loads, then fails on the first message. Raise the limit to 40 GB before you start the server. It resets when the Mac restarts, or when you set it to `0`.

```sh
sudo sysctl iogpu.wired_limit_mb=40960
```

Start the server on the Mac. Keep it on `127.0.0.1`, because Kronk has no login by default.

```sh
kronk server start --api-host=127.0.0.1:11435 -d
curl --fail http://localhost:11435/v1/liveness
```

Turn on Remote Login on the Mac in System Settings, General, Sharing, so the Ubuntu machine can connect with SSH.

On Ubuntu, [build the eval image](#run).

Open an SSH tunnel to the Mac in a second terminal and leave it running. Replace `<user>` and `<mac-host>` with your Mac login and host name. Stop any local Kronk server first, since it uses the same port.

```sh
ssh -N -L 11435:localhost:11435 <user>@<mac-host>
```

Check that Kronk on the Mac answers.

```sh
curl --fail http://localhost:11435/v1/liveness
```

Keep the Mac awake while the evals run. If it sleeps, the model stops replying and the eval times out. Keep it plugged in with the lid open, and leave this running in a terminal on the Mac.

```sh
caffeinate -i
```

Restart Kronk before you test a different model. Then do one short run that is not saved, so the time to load the model does not count in the results. Use the same `-crush` config as the run you want to save.

```sh
go run ./tools/run-evals -results "" -timeout 10m -network host -crush evals/crush/kronk-ornith-35b-mac.json evals/tinygo-verify/blink-no-alloc.yaml
```

Run the evals from the repo root.

```sh
go run ./tools/run-evals -keep -timeout 30m -network host -host m4-pro-48gb -crush evals/crush/kronk-ornith-35b-mac.json
```

To use another model, change the config file.

| Config | Model ID | Window | Use |
|--------|----------|--------|-----|
| `kronk-ornith-35b-mac.json` | `kronk/bartowski/Ornith-1.5-35B-A3B-Q4_K_M/AGENT` | 131K | A mixture of experts model with about 3B active, so it is fast. |
| `kronk-qwen3.8-27b-q6-mac.json` | `kronk/unsloth/Qwen3.8-27B-UD-Q6_K/AGENT` | 64K | Dense and slower. Try it if the 35B gets driver code or `machine` APIs wrong. |
| `kronk-ornith-9b-mac.json` | `kronk/bartowski/Ornith-1.5-9B-Q4_K_M/AGENT` | 256K | Same model as the single machine setup, with the full window. |
| `kronk-qwen4-35b-mac.json` | `kronk/unsloth/Qwen4-35B-A3B-UD-Q4_K_XL/AGENT` | 131K | Start here. A mixture of experts model with about 3B active. Memory is tight on a 48 GB Mac. Lower `context-window` in both configs if it does not load. |
| `kronk-inkling-2-mini-mac.json` | `kronk/unsloth/Inkling-2-Mini-UD-Q8_K_XL/AGENT` | 80K | A mixture of experts model. Raise the macOS GPU limit first. |
| `kronk-nemochonk-nano-95b-mac.json` | `kronk/ISTA-DASLab/NemoChonk-Nano-95B-A7B-Preview-GSQ-RCO-IQ2_S/AGENT` | 80K | A mixture of experts model. Raise the macOS GPU limit first and close other apps. |
| `kronk-muse-glimmer-30b-mac.json` | `kronk/unsloth/Muse-Glimmer-1.5-30B-UD-Q4_K_XL/AGENT` | 131K | Slower than the others. |
