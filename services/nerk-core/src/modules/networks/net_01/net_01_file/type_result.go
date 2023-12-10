package net_01_file

import (
	"nerk-core/src/modules/networks/net_01/net_01_type"
)

type Result struct {
	Success float64 `json:"success"`
}

func ResultFromNetwork(in *net_01_type.Network) Result {
	return Result{
		Success: in.ResultTrain.Success.Percentage(),
	}
}
