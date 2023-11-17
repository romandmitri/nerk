package dev

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/modules/experiment/exp01"
)

func CliDevRun(ctx *u_ctxtype_cli.Context) {
	r := exp01.RunnerNew(ctx)
	r.RunTrain()
	//r.RunTest()
}
