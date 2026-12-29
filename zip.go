package xlsx

import (
	"archive/zip"
	"io"
)

func writeStaticEntry(
	zw *zip.Writer,
	name string,
	content string,
) error {

	entry, err := zw.Create(name)
	if err != nil {
		return err
	}

	_, err = io.WriteString(entry, content)

	return err
}
func writeWorkbook(
	writer io.Writer,
	worksheet *Worksheet,
) (err error) {

	zw := zip.NewWriter(writer)

	defer func() {
		closeErr := zw.Close()

		if err == nil {
			err = closeErr
		}
	}()

	if err = writeStaticEntry(
		zw,
		"[Content_Types].xml",
		contentTypesXML,
	); err != nil {
		return err
	}

	if err = writeStaticEntry(
		zw,
		"_rels/.rels",
		rootRelsXML,
	); err != nil {
		return err
	}

	if err = writeStaticEntry(
		zw,
		"xl/workbook.xml",
		workbookXML,
	); err != nil {
		return err
	}

	if err = writeStaticEntry(
		zw,
		"xl/_rels/workbook.xml.rels",
		workbookRelsXML,
	); err != nil {
		return err
	}

	entry, err := zw.Create(
		"xl/worksheets/sheet1.xml",
	)
	if err != nil {
		return err
	}

	return writeWorksheetXMLTokens(
		entry,
		worksheet,
	)
}
