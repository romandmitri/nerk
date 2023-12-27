package mnist_01_file

import (
	"nerk-core/src/modules/networks/mnist_01/mnist_01_type"
)

type Edge mnist_01_type.Weight

func EdgeFromNetwork(in *mnist_01_type.Edge) *Edge {
	edge := Edge(in.Weight)
	return &edge
}

func (e *Edge) Weight() mnist_01_type.Weight {
	return mnist_01_type.Weight(*e)
}
