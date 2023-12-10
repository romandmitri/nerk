package network_type

import "nerk-core/src/common/utility/u_color"

type TypeInfo struct {
	Type    Type
	Color   u_color.Color
	Execute func(RunnerInstruction)
}

var typeInfoMap = make(map[Type]TypeInfo)

func RunnerRegister(info TypeInfo) {
	typeInfoMap[info.Type] = info
}
