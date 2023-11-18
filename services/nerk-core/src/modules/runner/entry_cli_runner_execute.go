package runner

import (
	"fmt"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/modules/runner/runner_type"
)

func CliRunnerExecute(ctx *u_ctxtype_cli.Context) {

	inRunnerType := ctx.GetArgKeyString("type")
	inIsTrain := ctx.GetArgKeyBool("isTrain")
	inIsTest := ctx.GetArgKeyBool("isTest")

	if inRunnerType == nil {
		ctx.Fail("Missing [type] key!")
	}

	runnerType := runner_type.RunnerType(*inRunnerType)
	if !runnerType.IsValid() {
		ctx.Fail(fmt.Sprintf("Type [%s] is NOT valid!", runnerType))
	}

	runnerInfo := runnerType.GetInfo()
	runnerInfo.Execute(runner_type.RunnerInstruction{
		IsTrain: inIsTrain,
		IsTest:  inIsTest,
	})
}
