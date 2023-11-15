package network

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

func (e Edge) Compute() Value {
	// TODO: reidenzon - Apply activation function!
	return Value(e.Weight) * e.PreviousNode.Value
}
