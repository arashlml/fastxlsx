package xlsx

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"io"
	"strconv"
	"testing"
	"time"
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

type AllTypesRecord struct {
	StringValue string
	IntValue    int
	Int8Value   int8
	Int16Value  int16
	Int32Value  int32
	Int64Value  int64

	UintValue   uint
	Uint8Value  uint8
	Uint16Value uint16
	Uint32Value uint32
	Uint64Value uint64

	Float32Value float32
	Float64Value float64

	BoolTrue  bool
	BoolFalse bool

	TimeValue time.Time

	PointerInt    *int64
	PointerString *string
	PointerFloat  *float64
	PointerBool   *bool
	PointerTime   *time.Time

	NilPointer *int64
	NilTime    *time.Time

	ZeroValue   int
	EmptyString string

	IgnoredField string `xlsx:"-"`
}

func TestWriteAllTypes(t *testing.T) {

	now := time.Date(
		2026, 12, 30,
		10, 30, 0,
		123_000_000,
		time.FixedZone("IRST", 3*3600+30*60),
	)

	number := int64(999)
	text := "Pointer String"
	decimal := 45.75
	active := false

	records := []AllTypesRecord{
		{
			StringValue: "Hello & <World> سلام",
			IntValue:    -100,
			Int8Value:   -8,
			Int16Value:  -1600,
			Int32Value:  -32000,
			Int64Value:  -640000,

			UintValue:   100,
			Uint8Value:  8,
			Uint16Value: 1600,
			Uint32Value: 32000,
			Uint64Value: 640000,

			Float32Value: 12.5,
			Float64Value: 125.75,

			BoolTrue:  true,
			BoolFalse: false,

			TimeValue: now,

			PointerInt:    &number,
			PointerString: &text,
			PointerFloat:  &decimal,
			PointerBool:   &active,
			PointerTime:   &now,

			NilPointer: nil,
			NilTime:    nil,

			ZeroValue:   0,
			EmptyString: "",

			IgnoredField: "Must not be exported",
		},
	}

	var buffer bytes.Buffer

	if err := Write(&buffer, records); err != nil {
		t.Fatalf("failed to write XLSX: %v", err)
	}

	// Open generated XLSX as a ZIP archive.

	zr, err := zip.NewReader(
		bytes.NewReader(buffer.Bytes()),
		int64(buffer.Len()),
	)
	if err != nil {
		t.Fatalf("invalid XLSX archive: %v", err)
	}

	// Read worksheet XML.

	part, err := zr.Open(
		"xl/worksheets/sheet1.xml",
	)
	if err != nil {
		t.Fatal(err)
	}
	defer part.Close()

	type XMLCell struct {
		Type  string `xml:"t,attr"`
		Value string `xml:"v"`
		Text  string `xml:"is>t"`
	}

	type XMLRow struct {
		Cells []XMLCell `xml:"c"`
	}

	type XMLSheet struct {
		Rows []XMLRow `xml:"sheetData>row"`
	}

	var sheet XMLSheet

	if err := xml.NewDecoder(part).Decode(&sheet); err != nil {
		t.Fatalf("invalid worksheet XML: %v", err)
	}

	// Validate number of rows.

	if len(sheet.Rows) != 2 {
		t.Fatalf(
			"expected 2 rows, got %d",
			len(sheet.Rows),
		)
	}

	expected := []struct {
		Header string
		Type   string
		Value  string
		Text   string
	}{
		{
			Header: "StringValue",
			Type:   "inlineStr",
			Text:   "Hello & <World> سلام",
		},
		{Header: "IntValue", Value: "-100"},
		{Header: "Int8Value", Value: "-8"},
		{Header: "Int16Value", Value: "-1600"},
		{Header: "Int32Value", Value: "-32000"},
		{Header: "Int64Value", Value: "-640000"},

		{Header: "UintValue", Value: "100"},
		{Header: "Uint8Value", Value: "8"},
		{Header: "Uint16Value", Value: "1600"},
		{Header: "Uint32Value", Value: "32000"},
		{Header: "Uint64Value", Value: "640000"},

		{Header: "Float32Value", Value: "12.5"},
		{Header: "Float64Value", Value: "125.75"},

		{Header: "BoolTrue", Type: "b", Value: "1"},
		{Header: "BoolFalse", Type: "b", Value: "0"},

		{
			Header: "TimeValue",
			Type:   "inlineStr",
			Text:   "2026-12-30 07:00:00.123",
		},

		{Header: "PointerInt", Value: "999"},

		{
			Header: "PointerString",
			Type:   "inlineStr",
			Text:   "Pointer String",
		},

		{Header: "PointerFloat", Value: "45.75"},
		{Header: "PointerBool", Type: "b", Value: "0"},

		{
			Header: "PointerTime",
			Type:   "inlineStr",
			Text:   "2026-12-30 07:00:00.123",
		},

		{Header: "NilPointer"},
		{Header: "NilTime"},

		{Header: "ZeroValue", Value: "0"},
		{Header: "EmptyString", Type: "inlineStr"},
	}

	headers := sheet.Rows[0].Cells
	cells := sheet.Rows[1].Cells

	// Validate column count.

	if len(headers) != len(expected) {
		t.Fatalf(
			"expected %d headers, got %d",
			len(expected),
			len(headers),
		)
	}

	if len(cells) != len(expected) {
		t.Fatalf(
			"expected %d cells, got %d",
			len(expected),
			len(cells),
		)
	}

	// Validate each cell independently.

	for i, want := range expected {

		t.Run(want.Header, func(t *testing.T) {

			if headers[i].Text != want.Header {
				t.Errorf(
					"header: expected %q, got %q",
					want.Header,
					headers[i].Text,
				)
			}

			got := cells[i]

			if got.Type != want.Type {
				t.Errorf(
					"type: expected %q, got %q",
					want.Type,
					got.Type,
				)
			}

			if got.Value != want.Value {
				t.Errorf(
					"value: expected %q, got %q",
					want.Value,
					got.Value,
				)
			}

			if got.Text != want.Text {
				t.Errorf(
					"text: expected %q, got %q",
					want.Text,
					got.Text,
				)
			}
		})
	}
}
