package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeSoftmax LogicType = "softmax"

func LogicSoftmaxRegister() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeSoftmax,
		Color: u_color.ColorYellow,
	})
}

type LogicSoftmax struct {
}

func (l *LogicSoftmax) Init(in *Layer) {

}

func (l *LogicSoftmax) ApplyInstance(in *Instance) {

}

func (l *LogicSoftmax) PrintContent() {

}

func (l *LogicSoftmax) PrintDetails() string {
	return fmt.Sprintf("")
}

func (l *LogicSoftmax) PumlDetails() string {
	return ""
}

func (l *LogicSoftmax) Type() LogicType {
	return LogicTypeSoftmax
}
