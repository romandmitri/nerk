package network_file

import "nerk-core/src/modules/network/network_type"

type EdgeList []*Edge

func EdgeListFromNetwork(inList network_type.EdgeList) EdgeList {
	edgeList := EdgeList{}
	for _, in := range inList {
		edgeList.Append(EdgeFromNetwork(in))
	}
	return edgeList
}

func (el *EdgeList) Append(in *Edge) {
	*el = append(*el, in)
}
