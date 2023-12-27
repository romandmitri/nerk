package mnist_01_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
)

// Deprecated: TODO: reidenzon - Make this an interface?!
type Layer struct {
	Network *Network

	Type  LayerType
	Label Label

	LayerPrevious *Layer
	LayerNext     *Layer

	Bias  *Node
	Nodes NodeList

	Activator Activator
}

type LayerNewInstruction struct {
	Network *Network

	Type  LayerType
	Label Label

	LayerPrevious *Layer

	IsBias     bool
	NodeLabels LabelList

	Activator Activator
}

func LayerNew(in LayerNewInstruction) *Layer {
	layer := &Layer{
		Network: in.Network,

		Type:  in.Type,
		Label: in.Label,

		LayerPrevious: in.LayerPrevious,

		Activator: in.Activator,
	}
	layer.Nodes = NodeListNew(NodeListNewInstruction{
		LayerPrevious: in.LayerPrevious,
		Layer:         layer,
		NodeLabels:    in.NodeLabels,
	})
	if in.IsBias {
		layer.Bias = NodeNew(NodeNewInstruction{
			Label:           "bias",
			LayerPrevious:   in.LayerPrevious,
			Layer:           layer,
			IsEdgesPrevious: false,
			Value:           1,
		})
	}
	if in.LayerPrevious != nil {
		in.LayerPrevious.LayerNextSet(layer)
	}
	return layer
}

func (l *Layer) ApplyValues(valueList ValueList) {
	l.Nodes.ApplyValues(valueList)
}

func (l *Layer) BackPropagate() {
	l.Nodes.ComputeDeltas()
	l.Nodes.ComputeWeights()
	if l.LayerPrevious != nil && l.LayerPrevious.Type != LayerTypeInput {
		l.LayerPrevious.BackPropagate()
	}
}

func (l Layer) CliPrintInput() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ Layer t[%s] label[%s] nl[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
		l.Nodes.CliLength(),
	))
	l.Bias.CliPrintBias()
	l.Nodes.CliPrintInput()
}

func (l Layer) CliPrintHidden() {
	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("  ↳ Layer t[%s] label[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
	))
	u_cli.PrintOut(fmt.Sprintf(" nl[%s]", l.Nodes.CliLength()))
	u_cli.PrintEnd("")
	l.Bias.CliPrintBias()
	l.Nodes.CliPrintHidden()
}

func (l Layer) CliPrintOutput() {
	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("  ↳ Layer t[%s] label[%s] nl[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
		l.Nodes.CliLength(),
	))
	l.Nodes.CliPrintOutput()
}

func (l Layer) ComputeValues() {
	l.Nodes.ComputeRaw()
	l.Activator.ActivateNodes(l.Nodes)
}

func (l *Layer) LayerNextSet(in *Layer) {
	l.LayerNext = in
	l.Nodes.LayerNextSet(in)
}

func (l Layer) Values() ValueList {
	return l.Nodes.Values()
}
