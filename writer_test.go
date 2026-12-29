package xlsx

import (
	"io"
	"strconv"
	"testing"
)

func BenchmarkWriteXLSX(b *testing.B) {

	records := generateRecords(100000)

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {

		if err := Write(io.Discard, records); err != nil {
			b.Fatal(err)
		}
	}
}
func BenchmarkWriteXLSXScaling(b *testing.B) {

	sizes := []int{
		1000,
		10000,
		100000,
		500000,
	}

	for _, size := range sizes {

		b.Run(strconv.Itoa(size), func(b *testing.B) {

			records := generateRecords(size)

			b.ReportAllocs()
			b.ResetTimer()

			for i := 0; i < b.N; i++ {

				if err := Write(
					io.Discard,
					records,
				); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
