package mnist_02

import (
	"fmt"
	"math"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type Value float64

func (v Value) Color() u_color.Color {
	if v == 0 {
		return u_color.ColorGrey
	}
	if v <= -.75 {
		return u_color.ColorRedLight
	}
	if v < -.25 {
		return u_color.ColorRed
	}
	if v < .25 {
		return u_color.ColorYellow
	}
	if v < .75 {
		return u_color.ColorGreen
	}
	return u_color.ColorGreenLight
}

func (v Value) CliPixel() string {
	return u_color.CliColor(v.Color(), v.Pixel())
}

func (v Value) CliString(d int) string {
	return u_color.CliColor(v.Color(), u_cli.PrintPadLeft(3+d, v.String(d)))
}

func (v Value) Float64() float64 {
	return float64(v)
}

func (v Value) Pixel() string {
	if v == 0 {
		return "░░"
	}
	if math.Abs(v.Float64()) < .5 {
		return "▒▒"
	}
	return "▓▓"
}

func (v Value) String(d int) string {
	format := fmt.Sprintf("%%.%df", d)
	return fmt.Sprintf(format, v)
}
