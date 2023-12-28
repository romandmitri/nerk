package class_v2

import "nerk-core/src/common/utility/u_color"

type BuilderType string

func (t BuilderType) Cli() string {
	return u_color.CliBlueLight(t.String())
}

func (t BuilderType) Puml() string {
	return u_color.PumlBlueLight(t.String())
}

func (t BuilderType) String() string {
	return string(t)
}
