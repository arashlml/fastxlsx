package xlsx

import (
	"fmt"
	"reflect"
)

type Column struct {
	Index  int
	Header string
	Kind   reflect.Kind
}

func extractSchema(t reflect.Type) ([]Column, error) {
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("expected struct, got %s", t.Kind())
	}

	columns := make([]Column, 0, t.NumField())

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip unexported fields
		if !field.IsExported() {
			continue
		}

		header := field.Tag.Get("xlsx")

		// Skip ignored fields
		if header == "-" {
			continue
		}

		// Default header
		if header == "" {
			header = field.Name
		}

		columns = append(columns, Column{
			Index:  i,
			Header: header,
			Kind:   field.Type.Kind(),
		})
	}

	return columns, nil
}
