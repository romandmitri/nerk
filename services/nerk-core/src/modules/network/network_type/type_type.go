package network_type

import "nerk-core/src/common/utility/u_color"

type RunnerType string

func (t RunnerType) Cli() string {
	return u_color.CliColor(t.Info().Color, t.String())
}

func (t RunnerType) Info() TypeInfo {
	if info, ok := typeInfoMap[t]; ok {
		return info
	}
	return TypeInfo{
		Type:   t,
		Color:  u_color.ColorGrey,
		Runner: nil,
	}
}

func (t RunnerType) IsValid() bool {
	_, ok := typeInfoMap[t]
	return ok
}

func (t RunnerType) Puml() string {
	return u_color.PumlColor(t.Info().Color, t.String())
}

func (t RunnerType) String() string {
	return string(t)
}
