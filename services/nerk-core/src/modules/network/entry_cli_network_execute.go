package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/modules/network/network_type"
)

func CliNetworkExecute(ctx *u_ctxtype_cli.Context) {

	inRunnerType := ctx.GetArgKeyString("network")
	if inRunnerType == nil {
		ctx.Fail("Missing [type] key!")
	}

	runnerType := network_type.Type(*inRunnerType)
	u_cli.PrintLn(fmt.Sprintf("Runner... network[%s]", runnerType.Cli()))
	if !runnerType.IsValid() {
		ctx.Fail(fmt.Sprintf("Type [%s] is NOT valid!", runnerType))
	}
	u_cli.PrintLnOk()

	u_cli.PrintLn("")
	u_cli.PrintLn("Executing...")

	runnerInfo := runnerType.Info()
	runnerInfo.Execute(network_type.RunnerInstruction{
		Ctx: ctx,
	})
}
