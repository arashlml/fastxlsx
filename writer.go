package xlsx

import (
	"fmt"
	"io"
	"reflect"
)

func Write[T any](
	writer io.Writer,
	records []T,
) error {

	columns, err := extractSchema(
		reflect.TypeFor[T](),
	)
	if err != nil {
		return err
	}

	if len(columns) == 0 {
		return fmt.Errorf("no exportable columns")
	}

	if len(columns) > 16384 {
		return fmt.Errorf("too many columns")
	}

	// One row is reserved for headers.
	if len(records) > 1048575 {
		return fmt.Errorf("too many records")
	}

	worksheet, err := buildWorksheet(
		records,
		columns,
	)
	if err != nil {
		return err
	}

	return writeWorkbook(
		writer,
		&worksheet,
	)
}
