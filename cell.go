package xlsx

import (
	"math"
	"time"
)

type CellKind uint8

const (
	CellEmpty CellKind = iota
	CellString
	CellInt
	CellUint
	CellFloat
	CellBool
	CellTime
)

type Cell struct {
	text string
	bits uint64
	kind CellKind
}

func Empty() Cell {
	return Cell{}
}

func String(value string) Cell {
	return Cell{
		kind: CellString,
		text: value,
	}
}
func DateTime(value time.Time) Cell {
	return Cell{
		kind: CellTime,
		bits: uint64(value.UnixMilli()),
	}
}

func (c Cell) DateTime() time.Time {
	return time.UnixMilli(int64(c.bits)).UTC()
}
func Int(value int64) Cell {
	return Cell{
		kind: CellInt,
		bits: uint64(value),
	}
}

func Uint(value uint64) Cell {
	return Cell{
		kind: CellUint,
		bits: value,
	}
}

func Float(value float64) Cell {
	return Cell{
		kind: CellFloat,
		bits: math.Float64bits(value),
	}
}

func Bool(value bool) Cell {
	var bits uint64

	if value {
		bits = 1
	}

	return Cell{
		kind: CellBool,
		bits: bits,
	}
}
func (c Cell) Kind() CellKind {
	return c.kind
}

func (c Cell) String() string {
	return c.text
}

func (c Cell) Int() int64 {
	return int64(c.bits)
}

func (c Cell) Uint() uint64 {
	return c.bits
}

func (c Cell) Float() float64 {
	return math.Float64frombits(c.bits)
}

func (c Cell) Bool() bool {
	return c.bits != 0
}

func (c Cell) IsEmpty() bool {
	return c.kind == CellEmpty
}
