package network

import (
	"nerk-core/src/modules/networks/mnist_01"
	"nerk-core/src/modules/networks/mnist_02"
)

func init() {
	registerTypes()
}

func registerTypes() {
	mnist_01.Register()
	mnist_02.Register()
}
