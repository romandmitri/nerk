package net_02_type

import "nerk-core/src/common/utility/u_color"

type ActivatorTypeInfo struct {
	Type  ActivatorType
	Color u_color.Color
}

var activatorTypeInfoMap = make(map[ActivatorType]ActivatorTypeInfo)

func ActivatorRegister(info ActivatorTypeInfo) {
	activatorTypeInfoMap[info.Type] = info
}

func init() {
	ActivatorRegisterEmpty()
	ActivatorRegisterRelu()
	ActivatorRegisterSigmoid()
	ActivatorRegisterSoftmax()
}
