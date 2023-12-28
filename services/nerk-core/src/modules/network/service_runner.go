package network

import (
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/modules/network/network_type"
)

var rm = network_type.RunnerMap{}

func Runner(ctx u_ctx.Interface, in network_type.RunnerType) network_type.Runner {
	return rm.GetGenerate(ctx, in)
}
