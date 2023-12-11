package net_02_type

import "nerk-core/src/common/utility/u_color"

type Shape string

func (s Shape) Cli() string {
	return u_color.CliMagenta(s.String())
}

func (s Shape) Puml() string {
	return u_color.PumlMagenta(s.String())
}

func (s Shape) String() string {
	return string(s)
}
