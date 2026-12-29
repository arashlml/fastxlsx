package xlsx

import (
	"reflect"
	"testing"
)

var worksheetSink Worksheet

func BenchmarkWorksheet(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		worksheetSink = newWorksheet(1000, 20)
	}
}
func BenchmarkWorksheetLarge(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		worksheetSink = newWorksheet(100000, 20)
	}
}

type BenchmarkRecord struct {
	ID     int64   `xlsx:"ID"`
	Name   string  `xlsx:"Name"`
	Score  float64 `xlsx:"Score"`
	Active bool    `xlsx:"Active"`
}

func generateRecords(count int) []BenchmarkRecord {
	records := make([]BenchmarkRecord, count)

	for i := range records {
		records[i] = BenchmarkRecord{
			ID:     int64(i),
			Name:   "Sample Name",
			Score:  float64(i) + 0.5,
			Active: i%2 == 0,
		}
	}

	return records
}
func BenchmarkBuildWorksheet(b *testing.B) {
	records := generateRecords(100000)

	columns, err := extractSchema(
		reflect.TypeFor[BenchmarkRecord](),
	)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {

		worksheet, err := buildWorksheet(
			records,
			columns,
		)
		if err != nil {
			b.Fatal(err)
		}

		worksheetSink = worksheet
	}
}
func BenchmarkAllocateSameWorksheet(b *testing.B) {
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		worksheetSink = newWorksheet(100001, 4)
	}
}
