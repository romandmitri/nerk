package mnist_01_file

import (
	"nerk-core/src/modules/networks/mnist_01/mnist_01_type"
)

type Result struct {
	Success float64 `json:"success"`
}

func ResultFromNetwork(in *mnist_01_type.Network) Result {
	return Result{
		Success: in.ResultTrain.Success.Percentage(),
	}
}
