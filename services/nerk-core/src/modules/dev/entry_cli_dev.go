package dev

import "nerk-core/src/entry/entry_cli/entry_cli_type"

const (
	CliRouteDevLicense entry_cli_type.Route = "dev-license"
	CliRouteDevRun     entry_cli_type.Route = "dev-run"
)

var CliRoutes = entry_cli_type.RouteInfoList{
	{
		Route:    CliRouteDevRun,
		Callback: CliDevRun,
	},
	{
		Route:    CliRouteDevLicense,
		Callback: CliDevLicense,
	},
}
