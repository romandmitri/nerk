package network_file

import "nerk-core/src/modules/network/network_type"

type LayerList []*Layer

func LayerListFromNetwork(inList network_type.LayerList) LayerList {
	layerList := LayerList{}
	for _, in := range inList {
		if in.Type == network_type.LayerTypeTruth {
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

func (ll LayerList) GetLayer(t network_type.LayerType) *Layer {
	for _, l := range ll {
		if l.Type == t {
			return l
		}
	}
	return nil
}

func (ll LayerList) Import(network *network_type.Network) network_type.LayerList {
	layerList := network_type.LayerList{}

	// Input, Hidden, Output.
	for _, layer := range ll {
		layerNew := network_type.LayerNew(network_type.LayerNewInstruction{
			Network: network,
			Type:    layer.Type,
			// TODO: reidenzon - Import this?!
			Label:         network_type.Label(layer.Type.String()),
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
	layerList.Append(network_type.LayerNew(network_type.LayerNewInstruction{
		Network:       network,
		Type:          network_type.LayerTypeTruth,
		Label:         network_type.Label(network_type.LayerTypeTruth.String()),
		LayerPrevious: layerList.Last(),
		IsBias:        false,
		NodeLabels:    ll.GetLayer(network_type.LayerTypeOutput).Nodes.Labels(),
		Activator:     &network_type.ActivatorOne{},
	}))

	return layerList
}
