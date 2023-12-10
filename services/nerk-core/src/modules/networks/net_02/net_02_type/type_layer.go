package net_02_type

import (
	"fmt"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/utility/u_guid"
)

type Layer struct {
	Network *Network

	Guid  u_guid.GUID
	Label string

	Logic Logic

	Inputs  LayerList
	Outputs LayerList
}

type LayerNewInstruction struct {
	Inputs LayerList
	Logic  Logic
}

func LayerNew(network *Network, label string, in LayerNewInstruction) *Layer {
	layer := &Layer{
		Network: network,
		Guid:    u_guid.NewShort(),
		Label:   label,
		Logic:   in.Logic,
		Inputs:  LayerList{},
		Outputs: LayerList{},
	}
	layer.ConnectInputs(in.Inputs)
	layer.Logic.Init(layer)
	return layer
}

func (l *Layer) ConnectInput(in *Layer) {
	l.Inputs.Append(in)
	in.Outputs.Append(l)
}

func (l *Layer) ConnectInputs(inList LayerList) {
	for _, in := range inList {
		l.ConnectInput(in)
	}
}

func (l *Layer) GetLayers() LayerList {
	list := LayerList{}
	list.Append(l)
	for _, layer := range l.Outputs {
		list.AppendList(layer.GetLayers())
	}
	return list
}

func (l *Layer) GetPumlId() u_puml.Id {
	return u_puml.IdNew(l.Guid.String())
}

func (l *Layer) GetPumlLayer() string {

	content := ""
	content += fmt.Sprintf("**%s**", l.Label)
	content += "\n=="
	content += fmt.Sprintf("\ntype: **%s**", l.Logic.Type().Puml())

	details := l.Logic.PumlDetails()
	if details != "" {
		content += "\n--"
		content += fmt.Sprintf("\n%s", details)
	}

	return fmt.Sprintf("rectangle %s [%s]",
		l.GetPumlId(),
		content,
	)
}

func (l *Layer) GetPumlLayerConnections() []string {
	list := make([]string, 0)
	for _, layer := range l.Outputs {
		list = append(list, fmt.Sprintf("%s --> %s\n",
			l.GetPumlId(),
			layer.GetPumlId(),
		))
	}
	return list
}
