package xlsx

import (
	"io"
	"reflect"
	"testing"
)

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
