package xlsx

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
)

func writeWorksheetXMLTokens(
	writer io.Writer,
	worksheet *Worksheet,
) error {

	encoder := xml.NewEncoder(writer)

	// Worksheet token
	worksheetStart := xml.StartElement{
		Name: xml.Name{Local: "worksheet"},
		Attr: []xml.Attr{
			{
				Name:  xml.Name{Local: "xmlns"},
				Value: "http://schemas.openxmlformats.org/spreadsheetml/2006/main",
			},
		},
	}

	// SheetData token
	sheetDataStart := xml.StartElement{
		Name: xml.Name{Local: "sheetData"},
	}

	// Reusable row token
	rowStart := xml.StartElement{
		Name: xml.Name{Local: "row"},
	}

	// Numeric and empty cell token
	numericCellStart := xml.StartElement{
		Name: xml.Name{Local: "c"},
	}

	// String cell token
	stringCellStart := xml.StartElement{
		Name: xml.Name{Local: "c"},
		Attr: []xml.Attr{
			{
				Name:  xml.Name{Local: "t"},
				Value: "inlineStr",
			},
		},
	}

	// Boolean cell token
	boolCellStart := xml.StartElement{
		Name: xml.Name{Local: "c"},
		Attr: []xml.Attr{
			{
				Name:  xml.Name{Local: "t"},
				Value: "b",
			},
		},
	}

	// Value token
	valueStart := xml.StartElement{
		Name: xml.Name{Local: "v"},
	}

	// Inline string token
	inlineStart := xml.StartElement{
		Name: xml.Name{Local: "is"},
	}

	// Text token
	textStart := xml.StartElement{
		Name: xml.Name{Local: "t"},
	}

	// Reusable buffer
	scratch := make([]byte, 0, 64)

	if err := encoder.EncodeToken(worksheetStart); err != nil {
		return err
	}

	if err := encoder.EncodeToken(sheetDataStart); err != nil {
		return err
	}

	for i := 0; i < worksheet.rowCount; i++ {

		if err := encoder.EncodeToken(rowStart); err != nil {
			return err
		}

		cells := worksheet.Row(i)

		for j := range cells {

			cell := &cells[j]

			scratch = scratch[:0]

			switch cell.Kind() {

			case CellString, CellTime:

				if err := encoder.EncodeToken(stringCellStart); err != nil {
					return err
				}

				if err := encoder.EncodeToken(inlineStart); err != nil {
					return err
				}

				if cell.Kind() == CellTime {

					scratch = cell.DateTime().AppendFormat(
						scratch[:0],
						"2006-01-02 15:04:05.000",
					)

				} else {

					scratch = append(scratch[:0], cell.String()...)
				}

				if err := writeXMLText(
					encoder,
					textStart,
					scratch,
				); err != nil {
					return err
				}

				if err := encoder.EncodeToken(inlineStart.End()); err != nil {
					return err
				}

				if err := encoder.EncodeToken(stringCellStart.End()); err != nil {
					return err
				}

			case CellInt:

				scratch = strconv.AppendInt(
					scratch,
					cell.Int(),
					10,
				)

				if err := writeXMLNumber(
					encoder,
					numericCellStart,
					valueStart,
					scratch,
				); err != nil {
					return err
				}

			case CellUint:

				scratch = strconv.AppendUint(
					scratch,
					cell.Uint(),
					10,
				)

				if err := writeXMLNumber(
					encoder,
					numericCellStart,
					valueStart,
					scratch,
				); err != nil {
					return err
				}

			case CellFloat:

				scratch = strconv.AppendFloat(
					scratch,
					cell.Float(),
					'g',
					-1,
					64,
				)

				if err := writeXMLNumber(
					encoder,
					numericCellStart,
					valueStart,
					scratch,
				); err != nil {
					return err
				}

			case CellBool:

				if cell.Bool() {
					scratch = append(scratch, '1')
				} else {
					scratch = append(scratch, '0')
				}

				if err := writeXMLNumber(
					encoder,
					boolCellStart,
					valueStart,
					scratch,
				); err != nil {
					return err
				}

			case CellEmpty:

				if err := encoder.EncodeToken(numericCellStart); err != nil {
					return err
				}

				if err := encoder.EncodeToken(numericCellStart.End()); err != nil {
					return err
				}

			default:
				return fmt.Errorf(
					"unsupported cell kind: %d",
					cell.Kind(),
				)
			}
		}

		if err := encoder.EncodeToken(rowStart.End()); err != nil {
			return err
		}
	}

	if err := encoder.EncodeToken(sheetDataStart.End()); err != nil {
		return err
	}

	if err := encoder.EncodeToken(worksheetStart.End()); err != nil {
		return err
	}

	return encoder.Flush()
}
func writeXMLText(
	encoder *xml.Encoder,
	start xml.StartElement,
	data []byte,
) error {

	if err := encoder.EncodeToken(start); err != nil {
		return err
	}

	if err := encoder.EncodeToken(
		xml.CharData(data),
	); err != nil {
		return err
	}

	return encoder.EncodeToken(start.End())
}
func writeXMLNumber(
	encoder *xml.Encoder,
	cellStart xml.StartElement,
	valueStart xml.StartElement,
	data []byte,
) error {

	if err := encoder.EncodeToken(cellStart); err != nil {
		return err
	}

	if err := writeXMLText(
		encoder,
		valueStart,
		data,
	); err != nil {
		return err
	}

	return encoder.EncodeToken(cellStart.End())
}
