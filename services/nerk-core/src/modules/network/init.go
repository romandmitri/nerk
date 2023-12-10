package network

import (
	"nerk-core/src/modules/networks/net_01"
	"nerk-core/src/modules/networks/net_02"
)

func init() {
	registerTypes()
}

func registerTypes() {
	net_01.Register()
	net_02.Register()
}
