package net_02_type

type NodeVector []*Node

func (v *NodeVector) Append(in *Node) {
	*v = append(*v, in)
}

func (v NodeVector) EdgeCount() int {
	count := 0
	for _, n := range v {
		count += n.Inputs.Length()
	}
	return count
}

func (v NodeVector) Length() int {
	return len(v)
}
