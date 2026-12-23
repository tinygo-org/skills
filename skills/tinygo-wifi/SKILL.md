---
name: tinygo-wifi
description: Connect an ESP32, ESP32-C3, ESP32-S3, ESP32-C5, or ESP32-C6 board to WiFi with tinygo.org/x/espradio, and use HTTP, MQTT, NTP, or ESP-NOW. Use when a TinyGo program on an ESP32 chip needs a network, an access point, or a web server.
license: BSD-3-Clause
---

# WiFi on ESP32 chips

This covers ESP32 chips that run TinyGo themselves. For other boards, see [Other WiFi chips](#other-wifi-chips).

## Get the package

Pick the version that fits your TinyGo. Check it with `tinygo version`.

```sh
go get tinygo.org/x/espradio@latest   # released TinyGo
go get tinygo.org/x/espradio@main     # TinyGo version that contains "-dev"
```

If the build fails inside the `espradio` package, the versions probably do not match. The ESP32-C5 needs the `-dev` versions of both.

## Start from an example

```sh
espradio=$(go list -m -f '{{.Dir}}' tinygo.org/x/espradio)
cat "$espradio"/examples/http-hello/main.go
```

| Task | Example |
|------|---------|
| Web server | `http-hello`, then `webserver` |
| HTTP request | `http-get` |
| MQTT | `mqtt` |
| Get the time | `ntp` |
| Be an access point | `ap`, `apwebserver` |
| List networks | `scan` |
| Send data between boards without a router | `espnow` |

Each one is described in https://github.com/tinygo-org/espradio/blob/main/examples/README.md.

## Connect and serve a page

```go
package main

import (
	"time"

	"github.com/soypat/lneto/http/httphi"
	"tinygo.org/x/drivers/netdev"
	"tinygo.org/x/drivers/netlink"
	esplink "tinygo.org/x/espradio/netlink"
)

// Set with -ldflags.
var ssid, password string

func main() {
	time.Sleep(2 * time.Second) // time to open the serial monitor

	link := &esplink.Esplink{}
	netdev.UseNetdev(link)
	must("connect", link.NetConnect(&netlink.ConnectParams{
		Ssid:       ssid,
		Passphrase: password,
	}))
	addr, err := link.Addr()
	must("address", err)
	println("http://" + addr.String())

	var mux httphi.MuxSlice
	mux.Handle("/", func(exch *httphi.Exchange) {
		exch.RespondString(httphi.StatusOK, "text/plain", "hello")
	})
	var router httphi.Router
	must("router", router.Configure(&mux, httphi.DefaultRouterConfig(4, 2048, mux.MaxPathValues())))
	must("serve", link.ListenAndServe(&router, 80))
}

func must(action string, err error) {
	for err != nil {
		println(action+":", err.Error())
		time.Sleep(time.Second)
	}
}
```

Run `go mod tidy` after you add the imports.

- After `UseNetdev` and `NetConnect`, the standard `net` package works too.
- Use `httphi` for servers that run for a long time. It does not allocate for each request. `net/http` works but uses much more memory.

## Network name and password

Never write them in a source file or commit them. Ask the person to put them in the environment, then pass them when you build.

```sh
tinygo flash -target=<target> -monitor -ldflags="-X main.ssid=$WIFI_SSID -X main.password=$WIFI_PASSWORD" .
```

They end up in the binary as plain text, so do not share it. Ask before you flash a board.

## Size and debugging

| Flag | Use |
|------|-----|
| `-tags=noslog` | Leaves out the network log code. Can save about 300 kB of flash. |
| `-tags=netlinkdebug` | Prints each network action |
| `-tags=pcapdebug` | Prints every packet |

Put more than one tag in a list with commas, like `-tags=netlinkdebug,pcapdebug`.

## If it does not connect

- Only the ESP32-C5 has 5 GHz. The other chips need a 2.4 GHz network.
- On the XIAO ESP32-C6, set GPIO3 low to turn on the antenna switch before you connect. Set GPIO14 low for the built-in antenna, or high for an external one.
- If the board resets or the signal is unstable, lower the power with `Config: espradio.Config{MaxTxPower: 40}` in `Esplink`. The range is 8 to 84.

## Other WiFi chips

- Pico W and Pico 2 W use https://github.com/soypat/cyw43439.
- Boards with a WiFi coprocessor, like the Arduino Nano 33 IoT or PyPortal, use a driver from `tinygo.org/x/drivers`, like `wifinina`. See `tinygo-drivers`.
- For Bluetooth on ESP32 chips, see `tinygo-bluetooth`.
