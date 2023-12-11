package net_02_type

import "nerk-core/src/common/utility/u_color"

type LogicType string

func (t LogicType) Info() LogicTypeInfo {
	if info, ok := logicTypeInfoMap[t]; ok {
		return info
	}
	return LogicTypeInfo{
		Type:  t,
		Color: u_color.ColorGrey,
	}
}

func (t LogicType) IsValid() bool {
	_, ok := logicTypeInfoMap[t]
	return ok
}

func (t LogicType) Puml() string {
	return u_color.PumlColor(t.Info().Color, t.String())
}

func (t LogicType) String() string {
	return string(t)
}

func (t LogicType) StringCli() string {
	return u_color.CliColor(t.Info().Color, t.String())
}
