---
name: tinygo-wireless
description: Send and receive with LoRa, LoRaWAN, Meshtastic, MeshCore, Zigbee, or Thread, and transmit Morse, WSPR, AFSK, or FSK4, with tinygo.org/x/wireless. Use when a TinyGo program uses one of these protocols or a radio like the SX126x, SX127x, SX128x, or STM32WL.
license: BSD-3-Clause
---

# Wireless protocols

For Bluetooth use `tinygo-bluetooth`. For WiFi use `tinygo-wifi`.

## Get the package

There is no release yet, so use `main`.

```sh
go get tinygo.org/x/wireless@main
```

This also picks a version of `tinygo.org/x/drivers` that works with it. Do not change it to `@latest`, which can be older.

## Pick the protocol

| Protocol | Radio | TinyGo |
|----------|-------|--------|
| LoRaWAN, Meshtastic | SX126x, SX127x, SX128x, STM32WL | released or `-dev` |
| MeshCore | SX126x, SX127x, STM32WL | released or `-dev` |
| Zigbee, Thread | built into the ESP32-C5 and ESP32-C6 | only `-dev` |
| Morse, WSPR, AFSK, FSK4, transmit only | SX127x, Si5351 | released or `-dev` |

Zigbee and Thread also need `go get tinygo.org/x/espradio@main`. Check your TinyGo with `tinygo version`.

Zigbee and Thread devices are end devices that are always on. They join a network that already exists.

## Start from an example

Clone the repo to read the examples. Some of them are not in the Go module.

```sh
wireless=$(mktemp -d)
git clone --depth 1 https://github.com/tinygo-org/wireless "$wireless"
ls "$wireless"/examples/*
```

| Task | Example | Notes |
|------|---------|-------|
| Send data to a LoRaWAN network | `lora/lorawan/basic-demo` | `lora/lorawan/README.md` |
| Register a device on The Things Network | | `lora/lorawan/TTN.md` |
| Chat on Meshtastic | `meshtastic/chat` | `meshtastic/README.md` |
| Chat on MeshCore | `meshcore/chat` | `meshcore/README.md` |
| Zigbee light | `zigbee/light` | `zigbee/README.md` |
| Send UDP over Thread | `thread/udp` | `thread/README.md` |
| Find Zigbee and Thread networks | `ieee802154/scan` | `ieee802154/README.md` |
| Transmit Morse, WSPR, AFSK, or FSK4 | `morse`, `wspr`, `afsk`, `fsk4` | a `README.md` in the folder of each protocol |

Copy the radio setup for your chip into the project. Do not import it from the examples, because the pins are fixed there.

| Radio | Setup in `examples` |
|-------|---------------------|
| STM32WL, like the LoRa-E5 | `lora/lorawan/common/stm32wlx.go` and the `rfswitch_` file for the board |
| SX126x | `lora/lorawan/common/sx126x.go` and `pins.go` |
| SX127x | `lora/lorawan/common/sx127x.go`, `featherwing.go`, and `pins.go` |
| SX128x | `lora/lorawan/common/sx128x.go` and `pins.go` |
| ESP32-C5, ESP32-C6 | `zigbee/light/radio_esp.go` and the `xiao_` file for the board |

If the radio is a separate module, ask the person how it is wired. Do not guess the pins.

## Pick the region

Each country allows different frequencies and power. Ask the person where the device will be used, unless they already said it. Never guess, because the wrong region can be illegal. Connect the antenna before you transmit.

| Protocol | Set | Example values |
|----------|-----|----------------|
| LoRaWAN | `Plan` | `&region.EU868Plan{}`, `&region.US915Plan{SubBand: 2}`, `&region.AU915Plan{SubBand: 2}`, `&region.WW2G4Plan{}` |
| Meshtastic | `Region` | `&meshtastic.US`, or `meshtastic.RegionByName("EU_868")` |
| MeshCore | `Preset` | `&meshcore.USA`, or `meshcore.PresetByName("EU/UK (Narrow)")` |

`RegionByName` and `PresetByName` return nil for an unknown name. The Things Network uses sub-band 2 in the US and Australia. The SX128x is a 2.4 GHz radio, so it needs `WW2G4Plan` or the Meshtastic region `LORA_24`.

WSPR, and Morse on amateur bands, need an amateur radio license. Ask the person for their call sign.

## LoRaWAN

This joins a network from a LoRa-E5 board and sends a message every minute.

```go
package main

import (
	"encoding/hex"
	"machine"
	"time"

	"tinygo.org/x/drivers/sx126x"
	"tinygo.org/x/wireless/lora/lorawan"
	"tinygo.org/x/wireless/lora/lorawan/region"
)

// Set with -ldflags.
var devEUI, joinEUI, appKey string

var dev lorawan.Device

func main() {
	time.Sleep(2 * time.Second) // time to open the serial monitor

	radio := sx126x.New(machine.SPI3)
	radio.SetDeviceType(sx126x.DEVICE_TYPE_SX1262)
	rfSwitch := sx126x.NewRFSwitchLoRaE5(machine.PA4, machine.PB5)
	must("radio", radio.SetRadioController(sx126x.NewRadioControl(rfSwitch)))
	if !radio.DetectDevice() {
		fail("radio not found")
	}
	radio.SetPublicNetwork(true)

	dev.Radio = radio
	dev.Plan = &region.US915Plan{SubBand: 2}
	dev.ADR = true
	setKey("devEUI", dev.DevEUI[:], devEUI)
	setKey("joinEUI", dev.JoinEUI[:], joinEUI)
	setKey("appKey", dev.AppKey[:], appKey)

	for {
		err := dev.Join()
		if err == nil {
			break
		}
		println("join:", err.Error())
		time.Sleep(15 * time.Second)
	}
	println("joined")

	payload := []byte("hello")
	for {
		time.Sleep(dev.DutyCycleWait())
		dl, err := dev.Send(1, payload)
		if err != nil {
			println("send:", err.Error())
		}
		if dl.Received {
			println("downlink on port", dl.Port)
		}
		time.Sleep(time.Minute)
	}
}

func setKey(name string, dst []byte, s string) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != len(dst) {
		fail(name + " is missing or wrong")
	}
	copy(dst, b)
}

func must(action string, err error) {
	if err != nil {
		fail(action + ": " + err.Error())
	}
}

func fail(msg string) {
	for {
		println(msg)
		time.Sleep(time.Second)
	}
}
```

Run `go mod tidy` after you add the imports.

- Keep payloads short and send rarely. Slow data rates allow only 11 bytes in the US and 51 bytes in Europe.
- The network rejects a join with a `DevNonce` it has seen. The sample starts again from 0 after each reset, so its first joins can fail. For real use, save `dev.DevNonce` and `dev.Session` in flash.

## Keys

Never write a LoRaWAN AppKey, a Thread dataset, or a private key in a source file or commit it. This includes tests. Use made up values there. Ask the person to put the values in the environment, then pass them when you build.

```sh
tinygo flash -target=lorae5 -monitor -ldflags="-X main.devEUI=$DEV_EUI -X main.joinEUI=$JOIN_EUI -X main.appKey=$APP_KEY" .
```

They end up in the binary as plain text, so do not share it. Ask before you flash a board.

## If it does not work

- On the SX127x set `SyncWord` to `meshtastic.SyncWord` or `meshcore.SyncWord` in the `Config`. The other radios use the default.
- Give `Process` a long timeout, like a minute, for Meshtastic and MeshCore. Short ones lose packets on the SX127x.
- MeshCore needs `-stack-size=8KB` on Cortex-M boards. Without it the board stops soon after the start.
- MeshCore needs the Unix time in `Clock`. Without it other nodes can ignore the device after a restart.
- Turn on permit join in Zigbee2MQTT or ZHA before a Zigbee device joins.
- On the XIAO ESP32-C6, set GPIO3 low to turn on the antenna switch. Set GPIO14 low for the built-in antenna, or high for an external one.
