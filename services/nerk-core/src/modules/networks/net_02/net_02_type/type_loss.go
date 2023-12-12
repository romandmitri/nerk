package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type Loss float64

func (l Loss) Cli() string {
	return u_color.CliRed(l.String())
}

func (l Loss) Float64() float64 {
	return float64(l)
}

func (l Loss) String() string {
	return fmt.Sprintf("%.8f", l)
}
