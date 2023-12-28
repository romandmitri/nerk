package class_v1_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_progress"
)

type NetworkResult struct {
	Label   Label
	Success *u_progress.Progress
}

func NetworkResultNew(label Label) *NetworkResult {
	return &NetworkResult{
		Label:   label,
		Success: u_progress.ProgressNew(0),
	}
}

func (nr *NetworkResult) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("↳ NetworkResult... label[%s] success %s",
		u_cli.PrintPadRight(8, nr.Label.CliString()),
		nr.Success.CliTo(),
	))
}

func (nr *NetworkResult) Increment(isCorrect bool) {
	nr.Success.TotalIncrement()
	if isCorrect {
		nr.Success.Increment()
	}
}
