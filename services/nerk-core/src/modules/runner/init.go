package runner

import "nerk-core/src/modules/runner/runner_type_mnist"

func init() {
	registerTypes()
}

func registerTypes() {
	runner_type_mnist.Register()
}
