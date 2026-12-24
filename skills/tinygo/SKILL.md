---
name: tinygo
description: Rules for Go code compiled with TinyGo for microcontrollers, WebAssembly, or small binaries. Use when a project builds with the tinygo command, imports the machine package, or targets a board, and to pick the right TinyGo skill for the task.
license: BSD-3-Clause
metadata:
  tinygo-version: "TODO"
---

# TinyGo

TinyGo is a Go compiler for small places. It is not the standard Go toolchain. Code that builds with `go build` may not build or run with TinyGo.

## Rules that always apply

1. Build with `tinygo`, not `go`, and always pass the target: `tinygo build -target=<target> .`
2. Not every standard library package works. Check [stdlib support](references/stdlib-support.md) before you import one.
3. Avoid heap allocations in loops and hot paths. See [memory and allocations](references/memory-and-allocs.md).
4. Never allocate, block, or print inside an interrupt handler. See [interrupts](references/interrupts.md).
5. Keep hardware access behind small interfaces, so the logic can be tested on the host with `go test`.

## Pick the next skill

| Task | Skill |
|------|-------|
| TinyGo is missing or the version is wrong | `tinygo-install` |
| Start a new project | `tinygo-new-project` |
| Check that a change builds and works | `tinygo-verify` |
| Put the program on a board, read serial output | `tinygo-flash` |
| Use a sensor, display, or other device | `tinygo-drivers` |
| Bluetooth | `tinygo-bluetooth` |
| WiFi on an ESP32 chip | `tinygo-wifi` |
| LoRa, LoRaWAN, Meshtastic, MeshCore, Zigbee, Thread, or Morse | `tinygo-wireless` |
| Pins, LED, I2C, SPI, UART for a board | `tinygo-boards` |
| Browser or WASI | `tinygo-wasm` |
| Native command line program | `tinygo-cli` |
| Breakpoints, backtraces, variable values | `tinygo-debug` |
| CPU or heap profile, find what is slow | `tinygo-profile` |

## Where to look things up

- API for a target: `tinygo doc -target=<target> machine.<Symbol>`. It uses the target's build tags, unlike `go doc`.
- Docs: https://tinygo.org/docs/
- Compiler and `machine` package source: https://github.com/tinygo-org/tinygo
- Drivers: https://github.com/tinygo-org/drivers
