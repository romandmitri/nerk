package network_file

import "nerk-core/src/modules/network/network_type"

type Layer struct {
	Type network_type.LayerType `json:"type"`

	ActivatorType network_type.ActivatorType `json:"activator"`

	Bias  *Node    `json:"bias,omitempty"`
	Nodes NodeList `json:"nodes"`
}
