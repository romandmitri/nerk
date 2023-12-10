package network

import "nerk-core/src/entry/entry_cli/entry_cli_type"

const (
	CliRouteNetworkExecute entry_cli_type.Route = "network-execute"
)

var CliRoutes = entry_cli_type.RouteInfoList{
	{
		Route:    CliRouteNetworkExecute,
		Callback: CliNetworkExecute,
	},
}
