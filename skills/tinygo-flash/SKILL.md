---
name: tinygo-flash
description: Flash a TinyGo program to a board, capture its serial output, and fix serial port access problems. Use when running on real hardware, when a script reads what a program prints over serial or misses some of it, or when flashing or the monitor fails.
license: BSD-3-Clause
compatibility: The scripts need bash and run on Linux and macOS.
---

# Flash a board

Ask the user before you flash. Flashing replaces the program on the board.

## Flash and monitor

```sh
tinygo flash -target=<target> -monitor .
```

List serial ports with `tinygo ports`. Pick one with `-port=<port>`.

Open only the monitor:

```sh
tinygo monitor -target=<target>
```

## Read serial output without a terminal

`tinygo monitor` and `-monitor` need a terminal. If you run commands without one, flash first and then read the port with the capture script.

```sh
tinygo flash -target=<target> -port=<port> .
scripts/capture-serial.sh -t 60 -e '^done$' <port>
```

The script waits for the port to come back after the board resets, and stops at the first line that matches `-e`. It exits 1 on timeout, and 3 if it cannot read the port. Use `-b <baud>` if the program does not use 115200.

## Programs whose output a script reads

The port comes back at an unknown time after flashing, so output printed right after startup can be lost. Do not sleep and then print once. Instead loop forever and print `start`, the results, then `end`, and capture one complete block.

```go
for {
	println("start")
	println("run step1")
	step1()
	println("run step2")
	step2()
	println("end")
}
```

```sh
scripts/capture-serial.sh -t 120 -s '^start$' -e '^end$' <port>
```

With `-s`, the block goes to stdout and every line also goes to stderr as it arrives. Print the name of each step before it runs, so a hang shows where it stopped.

## When flashing fails

Run the doctor script. It only reads and reports.

```sh
scripts/doctor-serial.sh
```

It reports missing ports, ports you cannot open, programs that hold a port open, and services that take ports on Linux. Do not change groups, udev rules, or other system settings yourself. Show the user the commands and let them run them.

"No device found" or a write that fails partway is almost always a USB problem, like a cable that only charges, a hub, or the board dropping off the bus. Ask the user to replug the board or try another cable, then flash again. Do not change the program or the driver because of these errors.

## Boards with a bootloader

Some boards, like the Raspberry Pi Pico, need to be put in bootloader mode first. The `tinygo-boards` reference for the board has the steps.

`tinygo flash` already resets boards that use a 1200 baud touch. If the board does not show up after that, do the touch yourself and wait a few seconds for its drive or a new port.

```sh
stty -f <port> 1200   # macOS
stty -F <port> 1200   # Linux
```

The port name can change after a reset. Run `tinygo ports` again.
