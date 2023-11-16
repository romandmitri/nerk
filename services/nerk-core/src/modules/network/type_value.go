package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type Value float64

func ValueNew(in float64) Value {
	return Value(in)
}

func (v Value) CliColor() (u_color.Color, string) {
	if v == 0 {
		return u_color.ColorGrey, "  "
	}
	if v <= -1 {
		return u_color.ColorRedLight, "░░"
	}
	if v < -.5 {
		return u_color.ColorRed, "░░"
	}
	if v < 0 {
		return u_color.ColorYellow, "░░"
	}
	if v < .5 {
		return u_color.ColorGreen, "▒▒"
	}
	return u_color.ColorGreenLight, "▓▓"
}

func (v Value) CliPixel() string {
	color, pixel := v.CliColor()
	return u_color.CliColor(color, pixel)
}

func (v Value) CliString() string {
	color, _ := v.CliColor()
	return u_color.CliColor(color, v.String())
}

func (v Value) Float64() float64 {
	return float64(v)
}

func (v Value) String() string {
	return fmt.Sprintf("%.2f", v)
}
