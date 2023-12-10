package net_01_file

import (
	"nerk-core/src/modules/networks/net_01/net_01_type"
)

type LayerList []*Layer

func LayerListFromNetwork(inList net_01_type.LayerList) LayerList {
	layerList := LayerList{}
	for _, in := range inList {
		if in.Type == net_01_type.LayerTypeTruth {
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

func (ll LayerList) GetLayer(t net_01_type.LayerType) *Layer {
	for _, l := range ll {
		if l.Type == t {
			return l
		}
	}
	return nil
}

func (ll LayerList) Import(network *net_01_type.Network) net_01_type.LayerList {
	layerList := net_01_type.LayerList{}

	// Input, Hidden, Output.
	for _, layer := range ll {
		layerNew := net_01_type.LayerNew(net_01_type.LayerNewInstruction{
			Network: network,
			Type:    layer.Type,
			// TODO: reidenzon - Import this?!
			Label:         net_01_type.Label(layer.Type.String()),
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
	layerList.Append(net_01_type.LayerNew(net_01_type.LayerNewInstruction{
		Network:       network,
		Type:          net_01_type.LayerTypeTruth,
		Label:         net_01_type.Label(net_01_type.LayerTypeTruth.String()),
		LayerPrevious: layerList.Last(),
		IsBias:        false,
		NodeLabels:    ll.GetLayer(net_01_type.LayerTypeOutput).Nodes.Labels(),
		Activator:     &net_01_type.ActivatorOne{},
	}))

	return layerList
}
