package net_02_type

import "nerk-core/src/common/utility/u_color"

type LogicTypeInfo struct {
	Type  LogicType
	Color u_color.Color
}

var logicTypeInfoMap = make(map[LogicType]LogicTypeInfo)

func LogicRegister(info LogicTypeInfo) {
	logicTypeInfoMap[info.Type] = info
}

func init() {
	LogicRegisterConvolution()
	LogicRegisterDense()
	LogicRegisterEmpty()
	LogicRegisterInputImage()
	LogicRegisterPooling()
	LogicRegisterTruth()
}
