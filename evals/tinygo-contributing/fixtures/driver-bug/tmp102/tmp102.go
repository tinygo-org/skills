// Package tmp102 implements a driver for the TMP102 temperature sensor.
//
// Datasheet: https://www.ti.com/lit/ds/symlink/tmp102.pdf
package tmp102

// milliCelsius converts the two bytes of the temperature register.
func milliCelsius(msb, lsb byte) int32 {
	raw := int32(msb)<<4 | int32(lsb)>>4
	return raw * 625 / 10
}
