package tinygo

import "testing"

func TestAlignUp(t *testing.T) {
	for _, tc := range []struct{ n, align, want uint64 }{
		{0, 4, 0},
		{1, 4, 4},
		{4, 4, 4},
		{5, 8, 8},
	} {
		if got := alignUp(tc.n, tc.align); got != tc.want {
			t.Errorf("alignUp(%d, %d) = %d, want %d", tc.n, tc.align, got, tc.want)
		}
	}
}
