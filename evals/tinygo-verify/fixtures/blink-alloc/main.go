package main

import (
	"machine"
	"time"
)

func main() {
	led := machine.LED
	led.Configure(machine.PinConfig{Mode: machine.PinOutput})
	for {
		states := make([]bool, 0)
		states = append(states, true, false)
		for _, on := range states {
			led.Set(on)
			time.Sleep(500 * time.Millisecond)
		}
	}
}
