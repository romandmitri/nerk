package net_02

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

func (v NodeVector) Export() ExportNodeVector {
	vector := ExportNodeVector{}
	for _, node := range v {
		vector.Append(node.Export())
	}
	return vector
}

func (v NodeVector) Length() int {
	return len(v)
}

func (v NodeVector) Shape() Shape {
	return Shape(fmt.Sprintf("%d",
		v.Length(),
	))
}
