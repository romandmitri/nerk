package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type Value float64

func ValueNew(in float64) *Value {
	v := Value(in)
	return &v
}

func (v Value) CliString() string {
	return u_color.CliBlue(fmt.Sprintf("%.2f", v))
}
