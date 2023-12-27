package mnist_01_file

import (
	"nerk-core/src/modules/networks/mnist_01/mnist_01_type"
)

type Layer struct {
	Type mnist_01_type.LayerType `json:"type"`

	ActivatorType mnist_01_type.ActivatorType `json:"activator"`

	Bias  *Node    `json:"bias,omitempty"`
	Nodes NodeList `json:"nodes"`
}
