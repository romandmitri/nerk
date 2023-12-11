package net_02_type

type NodeVector []*Node

func (v *NodeVector) Append(in *Node) {
	*v = append(*v, in)
}

func (v NodeVector) Length() int {
	return len(v)
}
