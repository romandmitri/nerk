package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/modules/network/network_type"
)

func CliNetworkExecute(ctx *u_ctxtype_cli.Context) {

	inRunnerType := ctx.GetArgKeyString("runner")
	if inRunnerType == nil {
		ctx.Fail("Missing [type] key!")
	}

	networkType := network_type.RunnerType(*inRunnerType)
	u_cli.PrintLn(fmt.Sprintf("Runner... network[%s]", networkType.Cli()))
	if !networkType.IsValid() {
		ctx.Fail(fmt.Sprintf("Type [%s] is NOT valid!", networkType))
	}
	u_cli.PrintLnOk()

	u_cli.PrintLn("")
	u_cli.PrintLn("Executing...")

	runner := Runner(ctx, networkType)
	runner.Execute()
}
