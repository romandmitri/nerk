package net_01_file

import (
	"nerk-core/src/modules/networks/net_01/net_01_type"
)

type Edge net_01_type.Weight

func EdgeFromNetwork(in *net_01_type.Edge) *Edge {
	edge := Edge(in.Weight)
	return &edge
}

func (e *Edge) Weight() net_01_type.Weight {
	return net_01_type.Weight(*e)
}
