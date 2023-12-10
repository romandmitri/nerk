package net_02_type

import "nerk-core/src/common/utility/u_color"

const LogicTypePooling LogicType = "pooling"

func LogicPoolingRegister() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypePooling,
		Color: u_color.ColorRed,
	})
}

type LogicPooling struct {
}

func (l *LogicPooling) Init(in *Layer) {

}

func (l *LogicPooling) PumlDetails() string {
	return ""
}

func (l *LogicPooling) Type() LogicType {
	return LogicTypePooling
}
