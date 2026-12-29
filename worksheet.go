package xlsx

import "reflect"

type Worksheet struct {
	cells    []Cell
	rowCount int
	colCount int
}

func newWorksheet(rows, cols int) Worksheet {
	return Worksheet{
		cells:    make([]Cell, rows*cols),
		rowCount: rows,
		colCount: cols,
	}
}
func (w *Worksheet) SetCell(row, col int, cell Cell) {
	index := row*w.colCount + col

	w.cells[index] = cell
}
func (w *Worksheet) Cell(row, col int) Cell {
	index := row*w.colCount + col

	return w.cells[index]
}
func (w *Worksheet) Row(index int) []Cell {
	start := index * w.colCount
	end := start + w.colCount

	return w.cells[start:end:end]
}

func buildWorksheet[T any](
	records []T,
	columns []Column,
) (Worksheet, error) {

	rowCount := len(records) + 1
	colCount := len(columns)

	worksheet := newWorksheet(rowCount, colCount)

	// Write headers
	for j, column := range columns {
		worksheet.SetCell(
			0,
			j,
			String(column.Header),
		)
	}

	// Write records
	values := reflect.ValueOf(records)

	for i := 0; i < values.Len(); i++ {

		record := values.Index(i)

		for j, column := range columns {

			field := record.Field(column.Index)

			cell, err := cellFromValue(field)
			if err != nil {
				return Worksheet{}, err
			}

			worksheet.SetCell(i+1, j, cell)
		}
	}

	return worksheet, nil
}
