# Agent rules

This project is built with TinyGo, not the standard Go toolchain.

- Target: the host
- Build: `tinygo build .`
- Run: `tinygo run .`

## Skills
Before you change code, open the skill that fits the task.

- Rules for all TinyGo code: `tinygo`
- Check a change: `tinygo-verify`
- Flash a board, or print output that a script reads: `tinygo-flash`
- Use a sensor, display, or other device: `tinygo-drivers`
- Pins and buses for a board: `tinygo-boards`
- Breakpoints, backtraces, or variable values: `tinygo-debug`

## Rules
- Avoid heap allocations in loops and interrupt handlers.
- Check that a standard library package works with TinyGo before you import it.
- Ask before changing system settings.
