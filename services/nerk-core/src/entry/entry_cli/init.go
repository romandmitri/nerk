package entry_cli

import (
	"nerk-core/src/entry/entry_cli/entry_cli_type"
	"nerk-core/src/modules/dev"
	"nerk-core/src/modules/network"
)

func init() {
	initRoutes()
}

func initRoutes() {
	entry_cli_type.Register(dev.CliRoutes)
	entry_cli_type.Register(network.CliRoutes)
}
