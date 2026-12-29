package xlsx

import "testing"

var cellSink Cell

func BenchmarkIntCell(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		cellSink = Int(int64(i))
	}
}

func BenchmarkFloatCell(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		cellSink = Float(float64(i) + 0.5)
	}
}
