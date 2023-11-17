package network_file

import "nerk-core/src/modules/network/network_type"

type Edge network_type.Weight

func EdgeFromNetwork(in *network_type.Edge) *Edge {
	edge := Edge(in.Weight)
	return &edge
}

func (e *Edge) Weight() network_type.Weight {
	return network_type.Weight(*e)
}
