package class_v1_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_float"
)

type Weight float64

func WeightNew() Weight {
	return Weight(u_float.RandomMinMax(-1, +1))
	//return Weight(u_float.RandomMinMax(-.5, +.5))
}

func (w Weight) CliColor() (u_color.Color, string) {
	if w == 0 {
		return u_color.ColorGrey, " "
	}
	if w <= -1 {
		return u_color.ColorRed, "▓"
	}
	if w < -.5 {
		return u_color.ColorRed, "▒"
	}
	if w < 0 {
		return u_color.ColorRed, "░"
	}
	if w < .25 {
		return u_color.ColorGreen, "░"
	}
	if w < .5 {
		return u_color.ColorGreen, "▒"
	}
	return u_color.ColorGreen, "▓"
}

func (w Weight) CliString() string {
	color, _ := w.CliColor()
	return u_color.CliColor(color, w.String())
}

func (w Weight) CliPixel() string {
	color, pixel := w.CliColor()
	return u_color.CliColor(color, pixel)
}

func (w Weight) String() string {
	return fmt.Sprintf("%.2f", w)
}
