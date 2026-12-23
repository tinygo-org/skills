---
name: tinygo-bluetooth
description: Write Bluetooth Low Energy programs with tinygo.org/x/bluetooth for microcontrollers, Linux, macOS, Windows, or the browser. Use when a program scans, connects, advertises, or offers a Bluetooth service, or when a Nordic board needs a SoftDevice.
license: BSD-3-Clause
---

# Bluetooth

## Get the package

Pick the version that fits your TinyGo. Check it with `tinygo version`.

```sh
go get tinygo.org/x/bluetooth@latest   # released TinyGo, or plain Go
go get tinygo.org/x/bluetooth@dev      # TinyGo version that contains "-dev"
```

If the build fails inside the `bluetooth` package, the versions probably do not match.

## Pick the role

- A central scans and connects to devices, like a phone does.
- A peripheral advertises and offers services, like a sensor does.

| Platform | Central | Peripheral | Build with |
|----------|---------|------------|------------|
| Linux, Windows | yes | yes | `go build` |
| macOS | yes | no | `go build`, on a Mac |
| Browser | yes | no | `tinygo build -target=wasm` |
| Nordic nRF52 | yes, not with SoftDevice S113 | yes | `tinygo build` |
| Nordic nRF51 | no | yes | `tinygo build` |
| ESP32, ESP32-C3, ESP32-S3 | yes | yes | `tinygo build` |
| ESP32-C5, ESP32-C6 | yes | yes | `tinygo build`, only with the `-dev` versions |
| Pico W, boards with NINA firmware | yes | yes | `tinygo build` |

## Start from an example

```sh
bluetooth=$(go list -m -f '{{.Dir}}' tinygo.org/x/bluetooth)
ls "$bluetooth"/examples
cat "$bluetooth"/examples/heartrate/main.go
```

| Task | Example |
|------|---------|
| Find devices | `scanner` |
| Connect and list services | `discover` |
| Read notifications from a device | `heartrate-monitor` |
| Offer a service and send notifications | `heartrate` |
| Send text both ways | `nusserver`, `nusclient` |
| Advertise only | `advertisement`, `beacon` |
| Pair with a device | `pairing-justworks`, `pairing-passkey` |
| Run in the browser | `webbluetooth` |

## Peripheral

This offers the battery service and updates its level.

```go
package main

import (
	"time"

	"tinygo.org/x/bluetooth"
)

var adapter = bluetooth.DefaultAdapter

func main() {
	must("enable", adapter.Enable())

	var level bluetooth.Characteristic
	must("add service", adapter.AddService(&bluetooth.Service{
		UUID: bluetooth.ServiceUUIDBattery,
		Characteristics: []bluetooth.CharacteristicConfig{{
			Handle: &level,
			UUID:   bluetooth.CharacteristicUUIDBatteryLevel,
			Value:  []byte{100},
			Flags:  bluetooth.CharacteristicReadPermission | bluetooth.CharacteristicNotifyPermission,
		}},
	}))

	adv := adapter.DefaultAdvertisement()
	must("configure", adv.Configure(bluetooth.AdvertisementOptions{
		LocalName:    "TinyGo",
		ServiceUUIDs: []bluetooth.UUID{bluetooth.ServiceUUIDBattery},
	}))
	must("advertise", adv.Start())

	for percent := byte(100); ; percent-- {
		if percent == 0 {
			percent = 100
		}
		level.Write([]byte{percent})
		time.Sleep(time.Second)
	}
}

func must(action string, err error) {
	if err != nil {
		panic(action + ": " + err.Error())
	}
}
```

- Standard services have names like `ServiceUUIDHeartRate`. For your own service use `bluetooth.ParseUUID` with a new random UUID.
- Keep each notification at 20 bytes or less, unless you checked the MTU.
- Do not block in a `WriteEvent` or scan callback. Send the data to a goroutine over a buffered channel.

## Nordic boards need a SoftDevice

The SoftDevice is the Bluetooth firmware from Nordic. It must be on the board, and the target must match it.

| Board | Target | SoftDevice |
|-------|--------|------------|
| Circuit Playground Bluefruit | `circuitplay-bluefruit` | already there |
| CLUE | `clue` | already there |
| Feather nRF52840 Express | `feather-nrf52840` | already there |
| ItsyBitsy nRF52840 | `itsybitsy-nrf52840` | already there |
| XIAO nRF52840 | `xiao-ble` | already there |
| nice!nano | `nicenano` | already there |
| micro:bit v1 | `microbit-s110v8` | you install S110, peripheral only |
| micro:bit v2 | `microbit-v2-s113v7` | you install S113, peripheral only |
| micro:bit v2 | `microbit-v2-s140v7` | you install S140, both roles |

For other boards, look for a target with the SoftDevice in its name.

```sh
tinygo targets | grep -E 's1[0-9]+v'
```

The steps to install a SoftDevice are in https://github.com/tinygo-org/bluetooth#nordic-semiconductor. This can erase the board, so ask the person first.

## Bluetooth Classic

Audio and other Bluetooth Classic (BR/EDR) features are in the `classic` packages. They need the `@dev` version. They work on Linux, the Pico W, and the original ESP32, but not on the ESP32-C3 or ESP32-S3. See https://github.com/tinygo-org/bluetooth#bluetooth-classic.
