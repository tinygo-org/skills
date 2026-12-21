---
name: tinygo-boards
description: Look up the TinyGo target name, pins, LED, I2C, SPI, UART, and flash method for a specific board. Use when code uses board pins or peripherals, or when choosing the -target flag.
license: BSD-3-Clause
metadata:
  tinygo-version: "0.46.0-dev-793bdb87"
---

# Boards

## Find the target name

```sh
tinygo targets | grep -i <name>
```

## Flash method and peripherals

Open `references/<target>.md` for the board, for example [pico](references/pico.md). Open only the one you need.

## Pins and peripherals

Ask `tinygo doc` for the exact symbol. It reads the installed TinyGo with the build tags of the target, so it matches what the compiler sees.

```sh
tinygo doc -target=<target> machine.Pin
tinygo doc -target=<target> machine.LED
tinygo doc -target=<target> machine.I2C0_SDA_PIN
tinygo doc -target=<target> machine.I2C.Configure
```

`machine.Pin` lists all pin names of the board. Default bus pin names differ between boards, for example `I2C0_SDA_PIN` or `SDA_PIN`. Check the `machine.Pin` output or the board file for the right name.

Do not run `tinygo doc -target=<target> machine` without a symbol. It hides the pins and prints a long list.

## TinyGo without `tinygo doc`

Older TinyGo versions do not have `tinygo doc`. Read the board file listed in `references/<target>.md` instead:

```sh
cat "$(tinygo env TINYGOROOT)/src/machine/board_<name>.go"
```

The references are generated for the TinyGo version in this skill's metadata. If the installed version differs, trust `tinygo doc` and the TinyGo source.
