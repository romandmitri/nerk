package dev

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/common/utility/u_thread"
	"nerk-core/src/modules/networks/class_v2"
)

func CliDevRun(ctx *u_ctxtype_cli.Context) {
	// TODO: reidenzon - Do something!
	cliDevRunThreadManager(ctx)
	//cliDevRunWeightAdd(ctx)
}

func cliDevRunThreadManager(ctx *u_ctxtype_cli.Context) {
	m := u_thread.ManagerNew(ctx, 4)
	for i := 0; i < 16; i++ {
		m.Execute(u_thread.TaskHeavyNew())
	}
	m.Wait()
	m.Close()
}

func cliDevRunWeightAdd(ctx *u_ctxtype_cli.Context) {
	w1 := class_v2.Value(-1)
	w2 := class_v2.Value(+1)

	in1 := class_v2.Value(-.01)
	in2 := class_v2.Value(+.01)

	for w := w1; w <= w2; w += .05 {
		println("")
		for in := in1; in <= in2; in += .005 {
			weight := class_v2.Weight{Value: w}
			weight.Add(in)
		}
	}
}
