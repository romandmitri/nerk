package class_v2

import (
	"fmt"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
)

type Layer struct {
	Network *Network

	Guid u_guid.GUID
	Name string

	Logic Logic

	// Deprecated: TODO: reidenzon - Move Stack into Logic if NOT all Layer(s) need it.
	Stack NodeStack

	IsThread bool

	InstanceApply      *Instance
	InstanceBackDelta  *Instance
	InstanceBackWeight *Instance

	Inputs  LayerList
	Outputs LayerList
}

type LayerNewInstruction struct {
	Inputs   LayerList
	IsThread bool
	Logic    Logic
}

func LayerNew(network *Network, name string, in LayerNewInstruction) *Layer {
	layer := &Layer{
		Network:  network,
		Guid:     u_guid.NewShort(),
		Name:     name,
		Logic:    in.Logic,
		IsThread: in.IsThread,
		Inputs:   LayerList{},
		Outputs:  LayerList{},
	}
	layer.ConnectInputs(in.Inputs)
	layer.Logic.Init(layer)
	return layer
}

func LayerImport(network *Network, in *ExportLayer) *Layer {
	layer := &Layer{
		Network: network,
		Guid:    in.Guid,
		Name:    in.Name,
		Inputs:  LayerList{},
		Outputs: LayerList{},
	}
	layer.ConnectInputs(network.LayersByGuidList(in.Inputs))
	layer.Logic = in.LogicType.Info().Import(layer, in.Logic)
	return layer
}

func (l *Layer) ApplyInstance(in *Instance) {
	for _, input := range l.Inputs {
		if input.InstanceApply != in {
			return
		}
	}
	l.Logic.ApplyInstance(in)
	l.InstanceApply = in
	for _, output := range l.Outputs {
		output.ApplyInstance(in)
	}
}

func (l *Layer) BackPropagateDelta(in *Instance) {
	for _, output := range l.Outputs {
		if output.InstanceBackDelta != in {
			return
		}
	}
	l.Logic.BackPropagateDelta()
	l.InstanceBackDelta = in
	for _, input := range l.Inputs {
		input.BackPropagateDelta(in)
	}
}

func (l *Layer) BackPropagateWeight(in *Instance) {
	for _, output := range l.Outputs {
		if output.InstanceBackWeight != in {
			return
		}
	}
	l.Logic.BackPropagateWeight()
	l.InstanceBackWeight = in
	for _, input := range l.Inputs {
		input.BackPropagateWeight(in)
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

func (l *Layer) GetLayers(list *LayerList) {
	if l == nil {
		return
	}
	for _, input := range l.Inputs {
		if !list.IsHas(input) {
			return
		}
	}
	list.Append(l)
	for _, output := range l.Outputs {
		output.GetLayers(list)
	}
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
	u_cli.PrintLn(fmt.Sprintf("Layer... name[%s] logic[%s] thread[%s] %s",
		u_color.CliColor(logicTypeInfo.Color, l.Name),
		logicTypeInfo.Type.Cli(),
		u_bool.CliString(u_bool.Pointer(l.IsThread)),
		l.Logic.PrintDetails(),
	))
	l.Logic.PrintContent()
}

func (l *Layer) PumlId() u_puml.Id {
	return u_puml.IdNew(l.Guid.String())
}

func (l *Layer) PumlLayer() string {

	content := ""
	content += fmt.Sprintf("**%s**", l.Name)
	content += "\n=="
	content += fmt.Sprintf("\ntype: **%s**", l.Logic.Type().Puml())
	if l.IsThread {
		content += fmt.Sprintf("\nthread: **%s**", u_bool.PumlString(u_bool.Pointer(l.IsThread)))
	}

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
