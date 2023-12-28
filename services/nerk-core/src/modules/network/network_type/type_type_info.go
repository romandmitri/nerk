package network_type

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx"
)

type TypeInfo struct {
	Type   RunnerType
	Color  u_color.Color
	Runner func(u_ctx.Interface) Runner
}

var typeInfoMap = make(map[RunnerType]TypeInfo)

func RunnerRegister(info TypeInfo) {
	typeInfoMap[info.Type] = info
}
