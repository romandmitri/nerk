package net_02_type

import "fmt"

type NodeVector []*Node

func (v *NodeVector) Append(in *Node) {
	*v = append(*v, in)
}

func (v NodeVector) EdgeCounter() EdgeCounter {
	ec := EdgeCounter{}
	for _, node := range v {
		for _, edge := range node.Inputs {
			ec.Append(edge)
		}
	}
	return ec
}

func (v NodeVector) Length() int {
	return len(v)
}

func (v NodeVector) Shape() Shape {
	return Shape(fmt.Sprintf("%d",
		v.Length(),
	))
}
