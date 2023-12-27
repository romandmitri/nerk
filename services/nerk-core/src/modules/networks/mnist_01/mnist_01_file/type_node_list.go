package mnist_01_file

import (
	"nerk-core/src/modules/networks/mnist_01/mnist_01_type"
)

type NodeList []*Node

func NodeListFromNetwork(inList mnist_01_type.NodeList) NodeList {
	nodeList := NodeList{}
	for _, in := range inList {
		nodeList.Append(NodeFromNetwork(in))
	}
	return nodeList
}

func (nl *NodeList) Append(in *Node) {
	*nl = append(*nl, in)
}

func (nl NodeList) Labels() mnist_01_type.LabelList {
	labelList := mnist_01_type.LabelList{}
	for _, node := range nl {
		labelList.Append(node.Label)
	}
	return labelList
}
