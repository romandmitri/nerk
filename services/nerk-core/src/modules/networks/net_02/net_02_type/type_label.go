package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type Label string

func LabelNewPixel(x, y int) Label {
	return Label(fmt.Sprintf("%d,%d", x, y))
}

func (l Label) Cli() string {
	return u_color.CliYellow(l.String())
}

func (l Label) String() string {
	return string(l)
}
