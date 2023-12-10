package net_02_type

type Node struct {
	Layer *Layer
	Label Label
	Value Value
}

type NodeInstruction struct {
	Layer *Layer
	Label Label
}

func NodeNew(in NodeInstruction) *Node {
	return &Node{
		Layer: in.Layer,
		Label: in.Label,
	}
}
