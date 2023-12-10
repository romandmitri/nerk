package net_01_file

import (
	"nerk-core/src/modules/networks/net_01/net_01_type"
)

type EdgeList []*Edge

func EdgeListFromNetwork(inList net_01_type.EdgeList) EdgeList {
	edgeList := EdgeList{}
	for _, in := range inList {
		edgeList.Append(EdgeFromNetwork(in))
	}
	return edgeList
}

func (el *EdgeList) Append(in *Edge) {
	*el = append(*el, in)
}
