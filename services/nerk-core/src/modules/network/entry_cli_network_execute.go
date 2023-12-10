package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/modules/network/network_type"
)

func CliNetworkExecute(ctx *u_ctxtype_cli.Context) {

	inRunnerType := ctx.GetArgKeyString("network")
	inIsTrain := ctx.GetArgKeyBool("isTrain")
	inIsTest := ctx.GetArgKeyBool("isTest")

	if inRunnerType == nil {
		ctx.Fail("Missing [type] key!")
	}

	runnerType := network_type.Type(*inRunnerType)
	if !runnerType.IsValid() {
		ctx.Fail(fmt.Sprintf("Type [%s] is NOT valid!", runnerType))
	}

	runnerInfo := runnerType.GetInfo()
	runnerInfo.Execute(network_type.RunnerInstruction{
		IsTrain: inIsTrain,
		IsTest:  inIsTest,
	})
}
