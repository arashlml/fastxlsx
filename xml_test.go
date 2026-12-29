package xlsx

import (
	"bytes"
	"io"
	"reflect"
	"testing"
)

func BenchmarkWriteWorksheetXML(b *testing.B) {
	records := generateRecords(100000)

	columns, err := extractSchema(
		reflect.TypeFor[BenchmarkRecord](),
	)
	if err != nil {
		b.Fatal(err)
	}

	worksheet, err := buildWorksheet(records, columns)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		err := writeWorksheetXML(
			io.Discard,
			&worksheet,
		)
		if err != nil {
			b.Fatal(err)
		}
	}
}
func TestWorksheetXMLTokens(t *testing.T) {

	records := generateRecords(10)

	columns, err := extractSchema(
		reflect.TypeFor[BenchmarkRecord](),
	)
	if err != nil {
		t.Fatal(err)
	}

	worksheet, err := buildWorksheet(records, columns)
	if err != nil {
		t.Fatal(err)
	}

	var original bytes.Buffer
	var optimized bytes.Buffer

	if err := writeWorksheetXML(
		&original,
		&worksheet,
	); err != nil {
		t.Fatal(err)
	}

	if err := writeWorksheetXMLTokens(
		&optimized,
		&worksheet,
	); err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(
		original.Bytes(),
		optimized.Bytes(),
	) {
		t.Fatalf(
			"XML mismatch\nOriginal:\n%s\nOptimized:\n%s",
			original.String(),
			optimized.String(),
		)
	}
}
func BenchmarkWriteWorksheetXMLTokens(b *testing.B) {

	records := generateRecords(100000)

	columns, err := extractSchema(
		reflect.TypeFor[BenchmarkRecord](),
	)
	if err != nil {
		b.Fatal(err)
	}

	worksheet, err := buildWorksheet(records, columns)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {

		err := writeWorksheetXMLTokens(
			io.Discard,
			&worksheet,
		)

		if err != nil {
			b.Fatal(err)
		}
	}
}
