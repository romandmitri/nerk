package class_v1_file

import (
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type EdgeList []*Edge

func EdgeListFromNetwork(inList class_v1_type.EdgeList) EdgeList {
	edgeList := EdgeList{}
	for _, in := range inList {
		edgeList.Append(EdgeFromNetwork(in))
	}
	return edgeList
}

func (el *EdgeList) Append(in *Edge) {
	*el = append(*el, in)
}
