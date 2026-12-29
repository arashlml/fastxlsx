# fastxlsx

A lightweight, low-allocation XLSX writer for Go, designed for exporting large slices of structs to spreadsheets.

fastxlsx focuses on one job: generating new Excel workbooks efficiently. It uses Go generics and reflection to discover columns, a compact typed cell model to avoid per-cell boxing, and the standard XML and ZIP packages to write XLSX files without buffering the complete XML document or compressed workbook internally.

> **Project status:** Early development. The current implementation is a focused XLSX exporter, not a general-purpose spreadsheet editor.

## Features

- Generic API accepting `[]T` where `T` is a struct.
- Automatic column discovery using reflection and `xlsx` struct tags.
- Compact typed cells with integer and floating-point values stored in a shared 64-bit field.
- Contiguous worksheet memory allocation instead of allocating each row or cell separately.
- Reusable XML tokens and byte buffers to reduce allocations during serialization.
- Direct XML-to-ZIP streaming through Go's standard library.
- Output to any `io.Writer`, including files, memory buffers, and HTTP responses.
- Support for strings, signed and unsigned integers, floating-point values, booleans, and pointers to supported scalar types. Nil pointer values produce empty cells.

## Installation

Once the repository is published as the root Go module, install it with:

```bash
go get github.com/arashlml/fastxlsx
```

The implementation uses generics and `reflect.TypeFor`, which require Go 1.22 or later. Also respect the Go version specified in `go.mod`.

## Quick start

```go
package main

import (
    "log"
    "os"

    "github.com/arashlml/fastxlsx"
)

type User struct {
    ID       int64    `xlsx:"ID"`
    FullName string   `xlsx:"Full Name"`
    Score    *float64 `xlsx:"Score"`
    Active   bool     `xlsx:"Active"`
    Internal string   `xlsx:"-"`
}

func main() {
    score := 18.5

    users := []User{
        {ID: 1, FullName: "Ali", Score: &score, Active: true},
        {ID: 2, FullName: "Arash", Score: nil, Active: false},
    }

    file, err := os.Create("report.xlsx")
    if err != nil {
        log.Fatal(err)
    }

    if err := fastxlsx.Write(file, users); err != nil {
        _ = file.Close()
        log.Fatal(err)
    }

    if err := file.Close(); err != nil {
        log.Fatal(err)
    }
}
```

### Column mapping

| Struct field declaration | Behavior |
| --- | --- |
| `Name string` | Uses `Name` as the column header. |
| ``Name string `xlsx:"Full Name"` `` | Uses `Full Name` as the column header. |
| ``Secret string `xlsx:"-"` `` | Excludes the field from the export. |
| Unexported fields | Skipped. |
| Pointer to a supported scalar | Writes the pointed-to value, or an empty cell if nil. |

Columns follow the struct field declaration order. The first worksheet row contains the headers.

### Public API

```go
func Write[T any](writer io.Writer, records []T) error
```

`Write` does not close the caller's writer. An error may leave a partially written workbook; callers should discard incomplete output when appropriate.

## Architecture

```text
[]T input records
        |
        v
Reflection-based schema extraction
        |
        v
Compact typed cells in a flat backing array
        |
        v
Reusable XML tokens and numeric formatting buffers
        |
        v
encoding/xml.Encoder -> archive/zip.Writer -> io.Writer
```

The current worksheet model stores all cells in memory. XML serialization and ZIP packaging then write directly to the destination writer. This avoids a full intermediate XML buffer, but it does not make the entire export constant-memory: worksheet storage grows with the number of cells.

## Benchmarks

Measurements from local development on Linux (`amd64`), using a 13th Gen Intel Core i7-13620H. The dataset contains four fields per record (integer, string, floating-point number, and boolean), plus a header row. The benchmarks exclude input-record generation and write the complete XLSX to `io.Discard`.

| Records | Cells | Time/op | Bytes allocated/op | Allocations/op |
| ---: | ---: | ---: | ---: | ---: |
| 1,000 | 4,004 | 1.23 ms | 183,866 | 89 |
| 10,000 | 40,004 | 11.21 ms | 1,666,578 | 94 |
| 100,000 | 400,004 | 106.54 ms | 13,141,588 | 93 |
| 500,000 | 2,000,004 | 533.94 ms | 64,562,076 | 102 |

In this scaling run, the record count increased 500x, while allocation count increased from 89 to 102. These measurements suggest near-constant allocation counts for this workload; they are not a guarantee for every type of input.

### XML serialization optimization

For the 100,000-record, four-column workload, switching from reflection-driven XML encoding to reusable XML tokens reduced serialization overhead substantially.

| XML serialization | Time/op | Bytes allocated/op | Allocations/op |
| --- | ---: | ---: | ---: |
| Initial encoder | 215.65 ms | 18,322,800 | 799,566 |
| Optimized token encoder | 77.94 ms | 5,248 | 15 |

That is approximately 2.77x faster with a 99.97% reduction in allocated bytes for this serialization-only test. It excludes worksheet construction and ZIP compression.

Reproduce the existing benchmarks from the package directory:

```bash
go test -run='^$' -bench='^BenchmarkWriteXLSXScaling$' -benchmem
go test -run='^$' -bench='^BenchmarkWriteWorksheetXMLTokens$' -benchmem
```

`B/op` is cumulative allocated memory, not peak resident memory. Results vary with the Go version, hardware, data distribution, writer, and compression workload. No comparative performance claims against Excelize or other XLSX libraries are made here.

## Scope and limitations

- One worksheet per workbook in the current implementation.
- Flat struct fields with supported scalar types and pointers to those types.
- Date/time values, nested structs, `database/sql` nullable structs, formulas, styles, and spreadsheet editing are not yet supported.
- All worksheet cells are materialized in memory. Very large datasets require sufficient RAM.
- Excel's worksheet limits apply: up to 1,048,576 rows (including the header) and 16,384 columns.
- Exact integer values beyond Excel's numeric precision may need to be supplied as strings.
- Cross-application compatibility and preservation of leading/trailing whitespace are still being validated. The optimized writer currently emits dense, ordered rows and cells without explicit coordinate attributes.

## Roadmap

- Extend support for date/time, nullable types, and nested-field mapping.
- Add multiple worksheets and configurable worksheet names.
- Improve input validation and round-trip compatibility tests.
- Explore row-streaming export for lower peak memory on very large datasets.
- Add comparative benchmarks against established Go XLSX libraries.

## Contributing

Bug reports, reproducible benchmark results, and pull requests are welcome. For performance changes, include the workload, Go version, hardware, and both before/after benchmark results where possible.
