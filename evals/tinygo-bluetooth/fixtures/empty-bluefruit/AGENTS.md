# Agent rules

This project is built with TinyGo, not the standard Go toolchain.

- Target: `circuitplay-bluefruit`
- Build: `tinygo build -target=circuitplay-bluefruit .`
- Flash: `tinygo flash -target=circuitplay-bluefruit -monitor .`
- Host tests: `go test ./internal/...`
- Allocations: `tinygo build -target=circuitplay-bluefruit -print-allocs='^(main\.|example.com/battery)' .`

## Skills
Before you change code, open the skill that fits the task.

- Rules for all TinyGo code: `tinygo`
- Check a change: `tinygo-verify`
- Flash a board, or print output that a script reads: `tinygo-flash`
- Use a sensor, display, or other device: `tinygo-drivers`
- Bluetooth: `tinygo-bluetooth`
- WiFi on an ESP32 chip: `tinygo-wifi`
- LoRa, LoRaWAN, Meshtastic, MeshCore, Zigbee, Thread, or Morse: `tinygo-wireless`
- Pins and buses for a board: `tinygo-boards`
- Breakpoints, backtraces, or variable values: `tinygo-debug`

## Layout
- `main.go` sets up hardware. It is the only place that imports `machine`.
- `internal/app` holds the logic. It must build and test with plain `go test`.

## Rules
- Avoid heap allocations in loops and interrupt handlers.
- Check that a standard library package works with TinyGo before you import it.
- Ask before flashing a board or changing system settings.
