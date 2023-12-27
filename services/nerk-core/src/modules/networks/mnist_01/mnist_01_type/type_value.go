package mnist_01_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type Value float64

func ValueNew(in float64) Value {
	return Value(in)
}

func (l Value) CliColor() (u_color.Color, string) {
	if l == 0 {
		return u_color.ColorGrey, "  "
	}
	if l <= -1 {
		return u_color.ColorRedLight, "░░"
	}
	if l < -.5 {
		return u_color.ColorRed, "░░"
	}
	if l < 0 {
		return u_color.ColorYellow, "░░"
	}
	if l < .5 {
		return u_color.ColorGreen, "▒▒"
	}
	return u_color.ColorGreenLight, "▓▓"
}

func (l Value) CliPixel() string {
	color, pixel := l.CliColor()
	return u_color.CliColor(color, pixel)
}

func (l Value) CliString() string {
	color, _ := l.CliColor()
	return u_color.CliColor(color, l.String())
}

func (l Value) CliStringAll() string {
	color, _ := l.CliColor()
	return u_color.CliColor(color, l.StringAll())
}

func (l Value) Float64() float64 {
	return float64(l)
}

func (l Value) String() string {
	return fmt.Sprintf("%.2f", l)
}

func (l Value) StringAll() string {
	return fmt.Sprintf("%f", l)
}
