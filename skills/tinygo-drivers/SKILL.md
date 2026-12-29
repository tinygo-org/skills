---
name: tinygo-drivers
description: Find a TinyGo driver for a sensor, display, or other device, learn the bus interface it needs, and fake the hardware in host tests. Use when code talks to an external device over I2C, SPI, UART, or GPIO.
license: BSD-3-Clause
---

# Device drivers

## Find a driver

Drivers live in `tinygo.org/x/drivers`. Each device has its own package, named after the chip. Always use the `dev` branch.

```sh
go get tinygo.org/x/drivers@dev
```

Do not change it to `@latest`.

List of devices: https://github.com/tinygo-org/drivers#currently-supported-devices

Read the example for the device in `examples/<device>/main.go` in the drivers repo before writing code.

## Read the API

After `go get`, ask `tinygo doc` for the package or symbol:

```sh
tinygo doc -target=<target> tinygo.org/x/drivers/<device>
tinygo doc -target=<target> tinygo.org/x/drivers/<device>.New
tinygo doc -target=<target> tinygo.org/x/drivers.I2C
```

If `tinygo doc` is not available, list the functions and read the example from the module cache:

```sh
drivers=$(go list -m -f '{{.Dir}}' tinygo.org/x/drivers)
grep -n '^func' "$drivers"/<device>/*.go
cat "$drivers"/examples/<device>/main.go
```

You need `New`, `Configure`, and the read functions with their units. Do not read the rest of the driver or the `machine` source unless the build fails.

## Bus interfaces

Drivers take interfaces, not `machine` types. This is what lets you test without hardware.

```go
type I2C interface {
	Tx(addr uint16, w, r []byte) error
}
```

`machine.I2C0` and similar satisfy these interfaces.

## Fake hardware in tests

Keep the logic in a package that does not import `machine`. Give it a small interface with only the driver methods it calls. This example reads a TMP102 temperature sensor.

`internal/app/app.go`:

```go
package app

type Thermometer interface {
	ReadTemperature() (int32, error)
}

// Celsius returns the temperature in whole degrees.
func Celsius(t Thermometer) (int32, error) {
	milli, err := t.ReadTemperature()
	if err != nil {
		return 0, err
	}
	return milli / 1000, nil
}
```

`internal/app/app_test.go`:

```go
package app

import (
	"errors"
	"testing"
)

type fakeThermometer struct {
	milli int32
	err   error
}

func (f fakeThermometer) ReadTemperature() (int32, error) { return f.milli, f.err }

func TestCelsius(t *testing.T) {
	got, err := Celsius(fakeThermometer{milli: 21500})
	if err != nil || got != 21 {
		t.Fatalf("got %d, %v, want 21", got, err)
	}
	if _, err := Celsius(fakeThermometer{err: errors.New("no reply")}); err == nil {
		t.Fatal("want an error")
	}
}
```

`main.go` sets up the bus and the driver:

```go
package main

import (
	"machine"
	"time"

	"example.com/sensor/internal/app"
	"tinygo.org/x/drivers/tmp102"
)

func main() {
	machine.I2C0.Configure(machine.I2CConfig{})
	sensor := tmp102.New(machine.I2C0)
	sensor.Configure(tmp102.Config{})
	for {
		c, err := app.Celsius(&sensor)
		if err != nil {
			println("read failed:", err.Error())
		} else {
			println("temperature:", c)
		}
		time.Sleep(time.Second)
	}
}
```

`I2CConfig{}` uses the default pins for the board. Run the tests with `go test ./internal/...`.

To test code that uses the driver itself, use the fake I2C devices in `tinygo.org/x/drivers/tester`.
