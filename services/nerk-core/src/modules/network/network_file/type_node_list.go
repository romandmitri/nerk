package network_file

import "nerk-core/src/modules/network/network_type"

type NodeList []*Node

func NodeListFromNetwork(inList network_type.NodeList) NodeList {
	nodeList := NodeList{}
	for _, in := range inList {
		nodeList.Append(NodeFromNetwork(in))
	}
	return nodeList
}

func (nl *NodeList) Append(in *Node) {
	*nl = append(*nl, in)
}

func (nl NodeList) Labels() network_type.LabelList {
	labelList := network_type.LabelList{}
	for _, node := range nl {
		labelList.Append(node.Label)
	}
	return labelList
}
