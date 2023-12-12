package net_02_type

import "nerk-core/src/common/utility/u_color"

type Shape string

func (s Shape) Cli() string {
	return u_color.CliCyan(s.String())
}

func (s Shape) Puml() string {
	return u_color.PumlCyan(s.String())
}

func (s Shape) String() string {
	return string(s)
}
