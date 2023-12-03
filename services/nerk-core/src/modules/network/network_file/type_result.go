package network_file

import "nerk-core/src/modules/network/network_type"

type Result struct {
	Success float64 `json:"success"`
}

func ResultFromNetwork(in *network_type.Network) Result {
	return Result{
		Success: in.ResultTrain.Success.Percentage(),
	}
}
