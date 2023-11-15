package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type Value float64

func ValueNew(in float64) Value {
	return Value(in)
}

func (v Value) CliString() string {
	c := u_color.ColorGrey
	if v <= -1 {
		c = u_color.ColorRedLight
	} else if v < -.5 {
		c = u_color.ColorRed
	} else if v < 0 {
		c = u_color.ColorYellow
	} else if v < .5 && v != 0 {
		c = u_color.ColorGreen
	} else if v >= .5 {
		c = u_color.ColorGreenLight
	}
	return u_color.CliColor(c, fmt.Sprintf("%.2f", v))
}
