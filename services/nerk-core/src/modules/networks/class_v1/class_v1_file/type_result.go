package class_v1_file

import (
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type Result struct {
	Success float64 `json:"success"`
}

func ResultFromNetwork(in *class_v1_type.Network) Result {
	return Result{
		Success: in.ResultTrain.Success.Percentage(),
	}
}
