package network_type

import "nerk-core/src/common/utility/u_color"

type Type string

func (t Type) Cli() string {
	return u_color.CliColor(t.Info().Color, t.String())
}

func (t Type) Info() TypeInfo {
	if info, ok := typeInfoMap[t]; ok {
		return info
	}
	return TypeInfo{
		Type:    t,
		Color:   u_color.ColorGrey,
		Execute: nil,
	}
}

func (t Type) IsValid() bool {
	_, ok := typeInfoMap[t]
	return ok
}

func (t Type) String() string {
	return string(t)
}
