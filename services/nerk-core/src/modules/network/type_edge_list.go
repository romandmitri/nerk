package network

import "nerk-core/src/modules/network/network_type"

type EdgeList []*Edge

func EdgeListNew(previousLayer *Layer) EdgeList {
	if previousLayer == nil {
		return EdgeList{}
	}

	edgeList := make(EdgeList, 0, 1+len(previousLayer.Nodes))

	// Bias.
	edgeList.Append(EdgeNew(EdgeNewInstruction{
		PreviousNode: previousLayer.Bias,
		Weight:       0,
	}))

	// Nodes.
	for _, node := range previousLayer.Nodes {
		edgeList.Append(EdgeNew(EdgeNewInstruction{
			PreviousNode: node,
			// TODO: reidenzon - Load weights from a source!
			Weight: WeightNew(),
		}))
	}

	return edgeList
}

func (el *EdgeList) Append(in *Edge) {
	*el = append(*el, in)
}

func (el EdgeList) Compute() network_type.Value {
	value := network_type.ValueNew(0)
	for _, edge := range el {
		value += edge.Compute()
	}
	return value
}
