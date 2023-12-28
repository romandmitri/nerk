package class_v1_file

import (
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type Layer struct {
	Type class_v1_type.LayerType `json:"type"`

	ActivatorType class_v1_type.ActivatorType `json:"activator"`

	Bias  *Node    `json:"bias,omitempty"`
	Nodes NodeList `json:"nodes"`
}
