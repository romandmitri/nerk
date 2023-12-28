package class_v1_file

import (
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type Edge class_v1_type.Weight

func EdgeFromNetwork(in *class_v1_type.Edge) *Edge {
	edge := Edge(in.Weight)
	return &edge
}

func (e *Edge) Weight() class_v1_type.Weight {
	return class_v1_type.Weight(*e)
}
