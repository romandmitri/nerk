package entry_api

import (
	"nerk-core/src/entry/entry_api/entry_api_type"
	"nerk-core/src/modules/cache"
	"nerk-core/src/modules/dev"
	"nerk-core/src/modules/diagram"
	"nerk-core/src/modules/network"
	"nerk-core/src/modules/socket"
)

func init() {
	initRoutes()
}

func initRoutes() {
	entry_api_type.Register(cache.ApiRoutes)
	entry_api_type.Register(dev.ApiRoutes)
	entry_api_type.Register(diagram.ApiRoutes)
	entry_api_type.Register(network.ApiRoutes)
	entry_api_type.Register(socket.ApiRoutes)
}
