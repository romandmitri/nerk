package class_v1_file

import (
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type NodeList []*Node

func NodeListFromNetwork(inList class_v1_type.NodeList) NodeList {
	nodeList := NodeList{}
	for _, in := range inList {
		nodeList.Append(NodeFromNetwork(in))
	}
	return nodeList
}

func (nl *NodeList) Append(in *Node) {
	*nl = append(*nl, in)
}

func (nl NodeList) Labels() class_v1_type.LabelList {
	labelList := class_v1_type.LabelList{}
	for _, node := range nl {
		labelList.Append(node.Label)
	}
	return labelList
}
