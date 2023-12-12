package net_02_type

import (
	"fmt"
	"math"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type Weight float64

func (w Weight) Color() u_color.Color {
	if w == 0 {
		return u_color.ColorGrey
	}
	if w <= -.75 {
		return u_color.ColorRedLight
	}
	if w < -.25 {
		return u_color.ColorRed
	}
	if w < .25 {
		return u_color.ColorYellow
	}
	if w < .75 {
		return u_color.ColorGreen
	}
	return u_color.ColorGreenLight
}

func (w Weight) CliPixel() string {
	return u_color.CliColor(w.Color(), w.Pixel())
}

func (w Weight) CliString() string {
	return u_color.CliColor(w.Color(), u_cli.PrintPadLeft(6, w.String()))
}

func (w Weight) Float64() float64 {
	return float64(w)
}

func (w Weight) Pixel() string {
	if w == 0 {
		return "░░"
	}
	if math.Abs(w.Float64()) < .5 {
		return "▒▒"
	}
	return "▓▓"
}

func (w Weight) Pointer() *Weight {
	return &w
}

func (w Weight) PrintPixel() {
	//u_cli.PrintOut(w.CliPixel())
	u_cli.PrintOut(w.CliString())
}

func (w Weight) String() string {
	return fmt.Sprintf("%.2f", w)
}
