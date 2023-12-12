package net_02_type

import "fmt"

type Label string

func LabelNewPixel(x, y int) Label {
	return Label(fmt.Sprintf("%d,%d", x, y))
}

func (l Label) String() string {
	return string(l)
}
