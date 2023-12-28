package class_v1_type

import "nerk-core/src/common/utility/u_color"

type ActivatorType string

func (t ActivatorType) CliString() string {
	return u_color.CliColor(t.Info().Color, t.String())
}

func (t ActivatorType) Info() ActivatorTypeInfo {
	if info, ok := activatorTypeInfoMap[t]; ok {
		return info
	}
	return ActivatorTypeInfo{
		Type:      t,
		Color:     u_color.ColorGrey,
		Activator: nil,
	}
}

func (t ActivatorType) String() string {
	return string(t)
}
