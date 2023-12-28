package class_v1_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type Loss float64

func (l Loss) CliColor() u_color.Color {
	if l >= 0 {
		return u_color.ColorGrey
	}
	if l < -.5 {
		return u_color.ColorRed
	}
	return u_color.ColorRedLight
}

func (l Loss) CliString() string {
	color := l.CliColor()
	return u_color.CliColor(color, l.String())
}

func (l Loss) Float64() float64 {
	return float64(l)
}

func (l Loss) String() string {
	return fmt.Sprintf("%.8f", l)
}
