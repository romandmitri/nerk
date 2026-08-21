package network

import (
	"nerk-core/src/modules/runners/cifar10_v1"
	"nerk-core/src/modules/runners/cifar10_v2"
	"nerk-core/src/modules/runners/mnist_v1"
	"nerk-core/src/modules/runners/mnist_v2"
	"nerk-core/src/modules/runners/mnist_v3"
)

func init() {
	registerTypes()
}

func registerTypes() {
	cifar10_v1.Register()
	cifar10_v2.Register()
	mnist_v1.Register()
	mnist_v2.Register()
	mnist_v3.Register()
}
