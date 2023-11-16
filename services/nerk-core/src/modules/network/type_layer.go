package network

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
	}
	layer.Nodes = NodeListNew(NodeListNewInstruction{
		LayerPrevious: in.LayerPrevious,
		Layer:         layer,
		NodeLabels:    in.NodeLabels,
		Activator:     in.Activator,
	})
	if in.IsBias {
		layer.Bias = NodeNew(NodeNewInstruction{
			Label:         "bias",
			LayerPrevious: in.LayerPrevious,
			Layer:         layer,
			Value:         1,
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
	if l.LayerPrevious != nil {
		l.LayerPrevious.BackPropagate()
	}
}

func (l Layer) CliPrintInput() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ Layer t[%s] label[%s] b[%s] nl[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
		l.Bias.Value.CliString(),
		u_cli.PrintPadLeft(4, l.Nodes.CliLength()),
	))
	l.Nodes.CliPrintInput()
}

func (l Layer) CliPrintHidden() {
	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("  ↳ Layer t[%s] label[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
	))
	if l.Bias != nil {
		u_cli.PrintOut(fmt.Sprintf(" b[%s]", l.Bias.Value.CliString()))
	}
	u_cli.PrintOut(fmt.Sprintf(" nl[%s]", u_cli.PrintPadLeft(4, l.Nodes.CliLength())))
	u_cli.PrintEnd("")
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

func (l Layer) CompueteValues() {
	l.Nodes.ComputeValues()
}

func (l *Layer) LayerNextSet(in *Layer) {
	l.LayerNext = in
	l.Nodes.LayerNextSet(in)
}

func (l Layer) Values() ValueList {
	return l.Nodes.Values()
}
