package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_progress"
)

type NetworkResult struct {
	Test  *u_progress.Progress
	Train *u_progress.Progress
}

func NetworkResultNew() *NetworkResult {
	return &NetworkResult{
		Test:  u_progress.ProgressNew(0),
		Train: u_progress.ProgressNew(0),
	}
}

func (r *NetworkResult) Tested(in *Instance) {
	r.Test.TotalIncrement()
	if in.Result.IsCorrect {
		r.Test.Increment()
	}
}

func (r *NetworkResult) Trained(in *Instance) {
	r.Train.TotalIncrement()
	if in.Result.IsCorrect {
		r.Train.Increment()
	}
}

func (r *NetworkResult) Print() {
	u_cli.PrintLn(fmt.Sprintf("↳ NetworkResult..."))
	u_cli.PrintLn(fmt.Sprintf("  ↳ Train... %s", r.Train.CliTo()))
	u_cli.PrintLn(fmt.Sprintf("  ↳ Test... %s", r.Test.CliTo()))
}
