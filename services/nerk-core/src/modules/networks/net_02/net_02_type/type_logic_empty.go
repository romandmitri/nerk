package net_02_type

import "nerk-core/src/common/utility/u_color"

const LogicTypeEmpty LogicType = "empty"

func LogicEmptyRegister() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeEmpty,
		Color: u_color.ColorGrey,
	})
}

type LogicEmpty struct {
}

func (l *LogicEmpty) Init(in *Layer) {

}

func (l *LogicEmpty) PumlDetails() string {
	return ""
}

func (l *LogicEmpty) Type() LogicType {
	return LogicTypeEmpty
}
