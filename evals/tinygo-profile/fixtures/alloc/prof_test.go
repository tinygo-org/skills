package prof

import "testing"

func BenchmarkWork(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Slow(100)
		Fast(100)
	}
}
