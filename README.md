# TinyGo agent skills

Agent skills that help coding agents write, build, test, and flash [TinyGo](https://tinygo.org) programs. The skills follow the [Agent Skills](https://agentskills.io) format, so any agent that supports it can load them.

## Skills

| Skill | Use it to |
|-------|-----------|
| `tinygo` | Learn the rules that always apply to TinyGo code. This is the entry point. |
| `tinygo-install` | Install TinyGo, switch versions, or use Docker |
| `tinygo-new-project` | Start a new project with a layout that can be tested on the host |
| `tinygo-verify` | Build, check size and allocations, run host and QEMU tests |
| `tinygo-flash` | Flash a board, open the serial monitor, fix serial port access |
| `tinygo-drivers` | Find a device driver and fake hardware in tests |
| `tinygo-boards` | Look up pins, peripherals, and the flash method for a board |
| `tinygo-wasm` | Build for the browser or WASI |
| `tinygo-cli` | Build small native command line programs |
| `tinygo-debug` | Debug with lldb or gdb on Linux, macOS, WebAssembly, or QEMU |
| `tinygo-profile` | Record CPU and heap profiles and read them with pprof |

## Install

Copy or link the folders under `skills/` to the place your agent reads skills from. For Claude Code:

```sh
git clone https://github.com/tinygo-org/skills
mkdir -p ~/.claude/skills
ln -s "$PWD"/skills/skills/* ~/.claude/skills/
```

The `tinygo-boards` references are generated for one TinyGo release. Check the `tinygo-version` field in each `SKILL.md` and use the skills that match your TinyGo version.

## Layout

```
skills/        one folder per skill
tools/         generators for references
evals/         tasks per skill, with checks that they passed
.github/       validation and regeneration workflows
```

## Contributing

See [AGENTS.md](AGENTS.md) for the rules, which apply to people and agents alike.

## License

BSD 3-Clause. See [LICENSE](LICENSE).
