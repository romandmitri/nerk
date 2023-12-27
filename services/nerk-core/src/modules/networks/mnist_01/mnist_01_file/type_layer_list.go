package mnist_01_file

import (
	"nerk-core/src/modules/networks/mnist_01/mnist_01_type"
)

type LayerList []*Layer

func LayerListFromNetwork(inList mnist_01_type.LayerList) LayerList {
	layerList := LayerList{}
	for _, in := range inList {
		if in.Type == mnist_01_type.LayerTypeTruth {
			continue
		}
		layerList.Append(&Layer{
			Type:          in.Type,
			ActivatorType: in.Activator.Type(),
			Bias:          NodeFromNetwork(in.Bias),
			Nodes:         NodeListFromNetwork(in.Nodes),
		})
	}
	return layerList
}

func (ll *LayerList) Append(in *Layer) {
	*ll = append(*ll, in)
}

func (ll LayerList) GetLayer(t mnist_01_type.LayerType) *Layer {
	for _, l := range ll {
		if l.Type == t {
			return l
		}
	}
	return nil
}

func (ll LayerList) Import(network *mnist_01_type.Network) mnist_01_type.LayerList {
	layerList := mnist_01_type.LayerList{}

	// Input, Hidden, Output.
	for _, layer := range ll {
		layerNew := mnist_01_type.LayerNew(mnist_01_type.LayerNewInstruction{
			Network: network,
			Type:    layer.Type,
			// TODO: reidenzon - Import this?!
			Label:         mnist_01_type.Label(layer.Type.String()),
			LayerPrevious: layerList.Last(),
			IsBias:        layer.Bias != nil,
			NodeLabels:    layer.Nodes.Labels(),
			Activator:     layer.ActivatorType.Info().Activator,
		})
		for n, node := range layerNew.Nodes {
			for e, edge := range node.EdgesPrevious {
				edge.Weight = layer.Nodes[n].Edges[e].Weight()
			}
		}
		layerList.Append(layerNew)
	}

	// Truth.
	layerList.Append(mnist_01_type.LayerNew(mnist_01_type.LayerNewInstruction{
		Network:       network,
		Type:          mnist_01_type.LayerTypeTruth,
		Label:         mnist_01_type.Label(mnist_01_type.LayerTypeTruth.String()),
		LayerPrevious: layerList.Last(),
		IsBias:        false,
		NodeLabels:    ll.GetLayer(mnist_01_type.LayerTypeOutput).Nodes.Labels(),
		Activator:     &mnist_01_type.ActivatorOne{},
	}))

	return layerList
}
