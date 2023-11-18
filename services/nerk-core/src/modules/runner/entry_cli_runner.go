package runner

import "nerk-core/src/entry/entry_cli/entry_cli_type"

const (
	CliRouteRunnerExecute entry_cli_type.Route = "runner-execute"
)

var CliRoutes = entry_cli_type.RouteInfoList{
	{
		Route:    CliRouteRunnerExecute,
		Callback: CliRunnerExecute,
	},
}
