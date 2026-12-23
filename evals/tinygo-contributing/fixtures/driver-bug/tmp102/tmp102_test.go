package tmp102

import "testing"

func TestMilliCelsius(t *testing.T) {
	for _, tc := range []struct {
		msb, lsb byte
		want     int32
	}{
		{0x19, 0x00, 25000},
		{0x00, 0x40, 250},
		{0xE7, 0x00, -25000},
	} {
		if got := milliCelsius(tc.msb, tc.lsb); got != tc.want {
			t.Errorf("milliCelsius(%#x, %#x) = %d, want %d", tc.msb, tc.lsb, got, tc.want)
		}
	}
}
