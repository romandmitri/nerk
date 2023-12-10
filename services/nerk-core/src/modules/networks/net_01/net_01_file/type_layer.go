package net_01_file

import (
	"nerk-core/src/modules/networks/net_01/net_01_type"
)

type Layer struct {
	Type net_01_type.LayerType `json:"type"`

	ActivatorType net_01_type.ActivatorType `json:"activator"`

	Bias  *Node    `json:"bias,omitempty"`
	Nodes NodeList `json:"nodes"`
}
