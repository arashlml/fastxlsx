package xlsx

import (
	"fmt"
	"reflect"
	"time"
)

func cellFromValue(v reflect.Value) (Cell, error) {

	// Dereference pointers
	for v.IsValid() && v.Kind() == reflect.Pointer {

		if v.IsNil() {
			return Empty(), nil
		}

		v = v.Elem()
	}
	if v.Type() == reflect.TypeFor[time.Time]() {

		if v.CanAddr() && v.Addr().CanInterface() {
			value := v.Addr().Interface().(*time.Time)

			return DateTime(*value), nil
		}

		return DateTime(v.Interface().(time.Time)), nil
	}

	if !v.IsValid() {
		return Empty(), nil
	}

	switch v.Kind() {

	case reflect.String:
		return String(v.String()), nil

	case reflect.Int,
		reflect.Int8,
		reflect.Int16,
		reflect.Int32,
		reflect.Int64:

		return Int(v.Int()), nil

	case reflect.Uint,
		reflect.Uint8,
		reflect.Uint16,
		reflect.Uint32,
		reflect.Uint64:

		return Uint(v.Uint()), nil

	case reflect.Float32,
		reflect.Float64:

		return Float(v.Float()), nil

	case reflect.Bool:
		return Bool(v.Bool()), nil

	default:
		return Cell{}, fmt.Errorf(
			"unsupported cell type: %s",
			v.Kind(),
		)
	}
}
