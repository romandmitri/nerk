package mnist_01_type

type EdgeList []*Edge

type EdgeListNewInstruction struct {
	LayerPrevious *Layer
	NodeNext      *Node
}

func EdgeListNew(in EdgeListNewInstruction) EdgeList {
	edgeList := EdgeList{}

	if in.LayerPrevious == nil {
		return edgeList
	}

	// Bias.
	if in.LayerPrevious.Bias != nil {
		edgeList.Append(EdgeNew(EdgeNewInstruction{
			NodePrevious: in.LayerPrevious.Bias,
			NodeNext:     in.NodeNext,
			Weight:       0,
		}))
	}

	isLayerOutput := in.NodeNext.Layer.Type == LayerTypeOutput
	isLayerTruth := in.NodeNext.Layer.Type == LayerTypeTruth

	// Nodes.
	for _, nodePrevious := range in.LayerPrevious.Nodes {

		// TODO: reidenzon - Load weights from a source!
		weight := WeightNew()

		if isLayerOutput {
			weight = 0
		}

		if isLayerTruth {
			weight = 1
			if nodePrevious.Index != in.NodeNext.Index {
				continue
			}
		}

		edgeList.Append(EdgeNew(EdgeNewInstruction{
			NodePrevious: nodePrevious,
			NodeNext:     in.NodeNext,
			Weight:       weight,
		}))
	}

	return edgeList
}

func (el *EdgeList) Append(in *Edge) {
	*el = append(*el, in)
}

func (el EdgeList) ComputeValueRaw() Value {
	value := ValueNew(0)
	for _, edge := range el {
		value += edge.ComputeValueRaw()
	}
	return value
}

func (el EdgeList) ComputeWeights() {
	// https://youtu.be/9RN2Wr8xvro?si=-Wk2_skxhEqSyi8p&t=765
	for _, edge := range el {
		edge.ComputeWeight()
	}
}
