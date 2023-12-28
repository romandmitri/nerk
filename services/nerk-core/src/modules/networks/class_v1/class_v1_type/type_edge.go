package class_v1_type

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

func (e Edge) ComputeValueRaw() Value {
	return Value(e.Weight) * e.NodePrevious.ValueNormal
}

func (e *Edge) ComputeWeight() {
	// https://www.youtube.com/watch?v=9RN2Wr8xvro&t=430s
	learnRate := e.NodeNext.Layer.Network.Learner.Rate
	e.Weight += Weight(-learnRate * e.NodeNext.DeltaNormal * e.NodePrevious.ValueNormal)
}
