package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeFlatten LogicType = "flatten"

func LogicRegisterFlatten() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeFlatten,
		Color: u_color.ColorGreen,
	})
}

type LogicFlatten struct {
}

func (l *LogicFlatten) Init(in *Layer) {

}

func (l *LogicFlatten) ApplyInstance(in *Instance) {

}

func (l *LogicFlatten) BackPropagate() {

}

func (l *LogicFlatten) PrintContent() {

}

func (l *LogicFlatten) PrintDetails() string {
	return fmt.Sprintf("")
}

func (l *LogicFlatten) PumlDetails() string {
	return ""
}

func (l *LogicFlatten) Type() LogicType {
	return LogicTypeFlatten
}
