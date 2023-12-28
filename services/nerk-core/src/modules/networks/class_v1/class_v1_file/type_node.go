package class_v1_file

import (
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type Node struct {
	Label class_v1_type.Label `json:"label,omitempty"`
	Edges EdgeList            `json:"edges,omitempty"`
}

func NodeFromNetwork(in *class_v1_type.Node) *Node {
	if in == nil {
		return nil
	}
	node := &Node{
		Edges: EdgeListFromNetwork(in.EdgesPrevious),
	}
	//if in.Layer.Type == network_type.LayerTypeOutput {
	node.Label = in.Label
	//}
	return node
}
