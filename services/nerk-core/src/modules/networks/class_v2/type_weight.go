package class_v2

import (
	"fmt"
	"math"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
)

type Weight struct {
	Guid  u_guid.GUID
	Value Value
}

func (w *Weight) Add(in Value) {
	// Basic.
	w.Value += in

	// Alternate.
	//v := w.Value
	//va := v.Abs()
	//f := Value(1 - va).Max(0)
	//d := in * f
	//w.Value += d
	//println(fmt.Sprintf("w[%s] += in[%s] x f[%s] = d[%s] => w[%s]", v.CliString(8), in.CliString(8), f.CliString(8), d.CliString(8), w.Value.CliString(8)))

	// Alternate.
	if w.Value >= 1 || w.Value <= -1 {
		w.Value *= .98
	}
}

func (w Weight) Color() u_color.Color {
	v := w.Value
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

func (w Weight) CliPixel() string {
	return u_color.CliColor(w.Color(), w.Pixel())
}

func (w Weight) CliString(d int) string {
	return u_color.CliColor(w.Color(), u_cli.PrintPadLeft(3+d, w.String(d)))
}

func (w Weight) Float64() float64 {
	return w.Value.Float64()
}

func (w Weight) Pixel() string {
	v := w.Value
	if v == 0 {
		return "░"
	}
	if math.Abs(v.Float64()) < .5 {
		return "▒"
	}
	return "▓"
}

func (w Weight) Pointer() *Weight {
	return &w
}

func (w Weight) PrintPixel() {
	u_cli.PrintOut(w.CliPixel())
	//u_cli.PrintOut(w.CliString(2))
}

func (w Weight) String(d int) string {
	format := fmt.Sprintf("%%.%df", d)
	return fmt.Sprintf(format, w.Value)
}
