package network_type

import "nerk-core/src/common/utility/u_ctx"

type Runner interface {
	Execute(in RunnerInstruction)
}

type RunnerInstruction struct {
	Ctx u_ctx.Interface

	IsTrain bool
	IsTest  bool
}
