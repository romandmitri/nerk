package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_float"
)

type Weight float64

func WeightNew() Weight {
	return Weight(u_float.RandomMinMax(-.5, +.5))
}

func (w Weight) CliString() string {
	c := u_color.ColorGrey
	if w <= -.5 {
		c = u_color.ColorRedLight
	} else if w < 0 {
		c = u_color.ColorRed
	} else if w < .5 && w != 0 {
		c = u_color.ColorGreen
	} else if w >= .5 {
		c = u_color.ColorGreenLight
	}
	return u_color.CliColor(c, w.String())
}

func (w Weight) String() string {
	return fmt.Sprintf("%.2f", w)
}
