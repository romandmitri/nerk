package network

import "nerk-core/src/modules/network/network_type"

type Edge struct {
	PreviousNode *Node
	Weight       Weight
}

type EdgeNewInstruction struct {
	PreviousNode *Node
	Weight       Weight
}

func EdgeNew(in EdgeNewInstruction) *Edge {
	return &Edge{
		PreviousNode: in.PreviousNode,
		Weight:       in.Weight,
	}
}

func (e Edge) Compute() network_type.Value {
	// TODO: reidenzon - ApplyValues activation function!
	return network_type.Value(e.Weight) * e.PreviousNode.Value
}
