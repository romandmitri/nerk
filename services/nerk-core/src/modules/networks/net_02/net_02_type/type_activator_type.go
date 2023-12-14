package net_02_type

import "nerk-core/src/common/utility/u_color"

type ActivatorType string

func (t ActivatorType) Cli() string {
	return u_color.CliColor(t.Info().Color, t.String())
}

func (t ActivatorType) Info() ActivatorTypeInfo {
	if info, ok := activatorTypeInfoMap[t]; ok {
		return info
	}
	return ActivatorTypeInfo{
		Type:  t,
		Color: u_color.ColorGrey,
	}
}

func (t ActivatorType) IsValid() bool {
	_, ok := activatorTypeInfoMap[t]
	return ok
}

func (t ActivatorType) Puml() string {
	return u_color.PumlColor(t.Info().Color, t.String())
}

func (t ActivatorType) String() string {
	return string(t)
}
