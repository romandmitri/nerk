package network

type Edge struct {
	NodePrevious *Node
	NodeNext     *Node

	Weight Weight
}

type EdgeNewInstruction struct {
	NodePrevious *Node
	NodeNext     *Node

	Weight Weight
}

func EdgeNew(in EdgeNewInstruction) *Edge {
	edge := &Edge{
		NodePrevious: in.NodePrevious,
		NodeNext:     in.NodeNext,
		Weight:       in.Weight,
	}
	in.NodePrevious.EdgesNext.Append(edge)
	return edge
}

func (e Edge) ComputeValue() Value {
	// TODO: reidenzon - ApplyValues activation function!
	return Value(e.Weight) * e.NodePrevious.Value
}

func (e *Edge) ComputeWeight() {
	// https://www.youtube.com/watch?v=9RN2Wr8xvro&t=430s
	n := e.NodeNext
	learnRate := n.Layer.Network.Learner.Rate
	e.Weight += Weight(-learnRate * n.Activator.Deactivate(n.Delta))
	//e.Weight += Weight(-learnRate * delta)
}
