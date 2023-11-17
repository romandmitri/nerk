package network_file

import "nerk-core/src/modules/network/network_type"

type Node struct {
	Label network_type.Label `json:"label,omitempty"`
	Edges EdgeList           `json:"edges,omitempty"`
}

func NodeFromNetwork(in *network_type.Node) *Node {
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
