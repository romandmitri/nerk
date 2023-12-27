package mnist_01_file

import (
	"nerk-core/src/modules/networks/mnist_01/mnist_01_type"
)

type Node struct {
	Label mnist_01_type.Label `json:"label,omitempty"`
	Edges EdgeList            `json:"edges,omitempty"`
}

func NodeFromNetwork(in *mnist_01_type.Node) *Node {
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
