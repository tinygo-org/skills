---
name: tinygo-drivers
description: Find a TinyGo driver for a sensor, display, or other device, learn the bus interface it needs, and fake the hardware in host tests. Use when code talks to an external device over I2C, SPI, UART, or GPIO.
license: BSD-3-Clause
---

# Device drivers

## Find a driver

Drivers live in `tinygo.org/x/drivers`. Each device has its own package, named after the chip.

```sh
go get tinygo.org/x/drivers@latest
```

List of devices: https://github.com/tinygo-org/drivers#currently-supported-devices

Read the example for the device in `examples/<device>/main.go` in the drivers repo before writing code.

## Read the API

After `go get`, ask `tinygo doc` for the package or symbol:

```sh
tinygo doc -target=<target> tinygo.org/x/drivers/<device>
tinygo doc -target=<target> tinygo.org/x/drivers/<device>.New
tinygo doc -target=<target> tinygo.org/x/drivers.I2C
```

Older TinyGo versions do not have `tinygo doc`. Read the source in the module cache: `go list -m -f '{{.Dir}}' tinygo.org/x/drivers`.

## Bus interfaces

Drivers take interfaces, not `machine` types. This is what lets you test without hardware.

```go
type I2C interface {
	Tx(addr uint16, w, r []byte) error
}
```

`machine.I2C0` and similar satisfy these interfaces.

## Fake hardware in tests

Use `tinygo.org/x/drivers/tester` for fake I2C devices, or write a small fake that implements the bus interface and returns fixed register values.

TODO: add a worked example.
