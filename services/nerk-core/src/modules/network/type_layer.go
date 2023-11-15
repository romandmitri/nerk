package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/modules/network/network_activator"
	"nerk-core/src/modules/network/network_type"
)

// Deprecated: TODO: reidenzon - Make this an interface?!
type Layer struct {
	Type  LayerType
	Label Label

	PreviousLayer *Layer

	Bias  *Node
	Nodes NodeList
}

type LayerNewInstruction struct {
	Type          LayerType
	Label         Label
	IsBias        bool
	PreviousLayer *Layer
	NodeLabels    LabelList
	Activator     network_activator.Activator
}

func LayerNew(in LayerNewInstruction) *Layer {
	layer := &Layer{
		Type:  in.Type,
		Label: in.Label,

		PreviousLayer: in.PreviousLayer,

		Nodes: NodeListNew(NodeListNewInstruction{
			PreviousLayer: in.PreviousLayer,
			NodeLabels:    in.NodeLabels,
			Activator:     in.Activator,
		}),
	}
	if in.IsBias {
		layer.Bias = NodeNew(NodeNewInstruction{
			Label: "bias",
			Value: 1,
		})
	}
	return layer
}

func (l *Layer) ApplyValues(valueList network_type.ValueList) {
	l.Nodes.ApplyValues(valueList)
}

func (l Layer) CliPrintInput() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ Layer t[%s] label[%s] bias[%s] nodes[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
		l.Bias.Value.CliString(),
		u_cli.PrintPadLeft(4, l.Nodes.CliLength()),
	))
	l.Nodes.CliPrintInput()
}

func (l Layer) CliPrint() {
	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("  ↳ Layer t[%s] label[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
	))
	if l.Bias != nil {
		u_cli.PrintOut(fmt.Sprintf(" bias[%s]", l.Bias.Value.CliString()))
	}
	u_cli.PrintOut(fmt.Sprintf(" nodes[%s]", u_cli.PrintPadLeft(4, l.Nodes.CliLength())))
	u_cli.PrintEnd("")
	l.Nodes.CliPrint()
}

func (l Layer) CliPrintTruth() {
	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("  ↳ Layer t[%s] label[%s]",
		l.Type.CliString(),
		l.Label.CliString(),
	))
	u_cli.PrintEnd("")
	l.Nodes.CliPrintTruth()
}

func (l Layer) Compute() {
	l.Nodes.Compute()
}
