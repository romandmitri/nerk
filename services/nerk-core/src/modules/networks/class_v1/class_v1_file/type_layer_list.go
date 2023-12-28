package class_v1_file

import (
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type LayerList []*Layer

func LayerListFromNetwork(inList class_v1_type.LayerList) LayerList {
	layerList := LayerList{}
	for _, in := range inList {
		if in.Type == class_v1_type.LayerTypeTruth {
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

func (ll LayerList) GetLayer(t class_v1_type.LayerType) *Layer {
	for _, l := range ll {
		if l.Type == t {
			return l
		}
	}
	return nil
}

func (ll LayerList) Import(network *class_v1_type.Network) class_v1_type.LayerList {
	layerList := class_v1_type.LayerList{}

	// Input, Hidden, Output.
	for _, layer := range ll {
		layerNew := class_v1_type.LayerNew(class_v1_type.LayerNewInstruction{
			Network: network,
			Type:    layer.Type,
			// TODO: reidenzon - Import this?!
			Label:         class_v1_type.Label(layer.Type.String()),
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
	layerList.Append(class_v1_type.LayerNew(class_v1_type.LayerNewInstruction{
		Network:       network,
		Type:          class_v1_type.LayerTypeTruth,
		Label:         class_v1_type.Label(class_v1_type.LayerTypeTruth.String()),
		LayerPrevious: layerList.Last(),
		IsBias:        false,
		NodeLabels:    ll.GetLayer(class_v1_type.LayerTypeOutput).Nodes.Labels(),
		Activator:     &class_v1_type.ActivatorOne{},
	}))

	return layerList
}
