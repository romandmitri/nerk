package network_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_progress"
)

type NetworkResult struct {
	Success *u_progress.Progress
}

type NetworkResultInstruct struct {
}

func NetworkResultNew() *NetworkResult {
	return &NetworkResult{
		Success: u_progress.ProgressNew(0),
	}
}

func (nr *NetworkResult) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("↳ NetworkResult..."))
	u_cli.PrintLn(fmt.Sprintf("    ↳ Success %s", nr.Success.CliTo()))
}
