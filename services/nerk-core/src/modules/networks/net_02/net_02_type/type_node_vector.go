package net_02_type

type NodeVector []*Node

func NodeVectorNewFromLabels(layer *Layer, inList LabelList) NodeVector {
	list := NodeVector{}
	for _, in := range inList {
		list.Append(NodeNew(NodeInstruction{
			Layer: layer,
			Label: in,
		}))
	}
	return list
}

func (nv *NodeVector) Append(in *Node) {
	*nv = append(*nv, in)
}

func (nv NodeVector) Length() int {
	return len(nv)
}
