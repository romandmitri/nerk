package net_02_type

import "nerk-core/src/common/utility/u_color"

const LogicTypeConvolution LogicType = "convolution"

func LogicConvolutionRegister() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeConvolution,
		Color: u_color.ColorBlue,
	})
}

type LogicConvolution struct {
}

func (l *LogicConvolution) Init(in *Layer) {

}
func (l *LogicConvolution) PumlDetails() string {
	return ""
}

func (l *LogicConvolution) Type() LogicType {
	return LogicTypeConvolution
}
