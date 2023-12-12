package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeEmpty LogicType = "empty"

func LogicRegisterEmpty() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeEmpty,
		Color: u_color.ColorGrey,
	})
}

type LogicEmpty struct {
}

func (l *LogicEmpty) Init(in *Layer) {

}

func (l *LogicEmpty) ApplyInstance(in *Instance) {

}

func (l *LogicEmpty) BackPropagate() {

}

func (l *LogicEmpty) PrintContent() {

}

func (l *LogicEmpty) PrintDetails() string {
	return fmt.Sprintf("")
}

func (l *LogicEmpty) PumlDetails() string {
	return ""
}

func (l *LogicEmpty) Type() LogicType {
	return LogicTypeEmpty
}
