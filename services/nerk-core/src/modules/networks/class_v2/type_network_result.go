package class_v2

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

func (r *NetworkResult) Export() ExportNetworkResult {
	return ExportNetworkResult{
		Test: r.Test.Percentage(),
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
	if r.Train.TotalGet() > 0 {
		u_cli.PrintLn(fmt.Sprintf("  ↳ Train... %s", r.Train.CliTo()))
	}
	if r.Test.TotalGet() > 0 {
		// TODO: reidenzon - Need a better arrow! ⟸⨳⯇
		u_cli.PrintLn(fmt.Sprintf("  ↳ Test... %s ⯇⯇⯇", r.Test.CliTo()))
	}
}
