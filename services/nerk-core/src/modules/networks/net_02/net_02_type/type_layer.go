package net_02_type

import (
	"fmt"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
)

type Layer struct {
	Network *Network

	Guid  u_guid.GUID
	Label string

	Logic Logic

	// Deprecated: TODO: reidenzon - Move Stack into Logic if NOT all Layer(s) need it.
	Stack NodeMatrixStack

	InstanceInput  *Instance
	InstanceOutput *Instance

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

func (l *Layer) ApplyInstance(in *Instance) {

	for _, input := range l.Inputs {
		if input.InstanceInput != in {
			return
		}
	}

	l.Logic.ApplyInstance(in)
	l.InstanceInput = in

	for _, output := range l.Outputs {
		output.ApplyInstance(in)
	}
}

func (l *Layer) BackPropagate(in *Instance) {

	for _, output := range l.Outputs {
		if output.InstanceOutput != in {
			return
		}
	}

	l.Logic.BackPropagate()
	l.InstanceOutput = in

	for _, input := range l.Inputs {
		input.BackPropagate(in)
	}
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

func (l *Layer) NodeMax() *Node {
	var n *Node
	for _, matrix := range l.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				if n == nil || node.Value > n.Value {
					n = node
				}
			}
		}
	}
	return n
}

func (l *Layer) Print() {
	logicTypeInfo := l.Logic.Type().Info()
	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Layer... name[%s] logic[%s] %s",
		u_color.CliColor(logicTypeInfo.Color, l.Label),
		logicTypeInfo.Type.StringCli(),
		l.Logic.PrintDetails(),
	))
	l.Logic.PrintContent()
	for _, layer := range l.Outputs {
		layer.Print()
	}
}

func (l *Layer) PumlId() u_puml.Id {
	return u_puml.IdNew(l.Guid.String())
}

func (l *Layer) PumlLayer() string {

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
		l.PumlId(),
		content,
	)
}

func (l *Layer) PumlLayerConnections() []string {
	list := make([]string, 0)
	for _, layer := range l.Outputs {
		line := fmt.Sprintf("%s --> %s", l.PumlId(), layer.PumlId())
		list = append(list, line)
	}
	return list
}
