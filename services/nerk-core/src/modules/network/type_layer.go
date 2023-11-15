package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
)

type Layer struct {
	Label Label

	PreviousLayer *Layer

	Bias  *Node
	Nodes NodeList
}

type LayerNewInstruction struct {
	Label         Label
	PreviousLayer *Layer
	NodeLabels    LabelList
}

func LayerNew(in LayerNewInstruction) *Layer {
	return &Layer{
		Label: in.Label,

		PreviousLayer: in.PreviousLayer,

		Bias: NodeNew(NodeNewInstruction{
			Label: "bias",
			Value: 1,
		}),

		Nodes: NodeListNew(NodeListNewInstruction{
			PreviousLayer: in.PreviousLayer,
			NodeLabels:    in.NodeLabels,
		}),
	}
}

func (l *Layer) Apply(in *Instance) {
	l.Nodes.Apply(in)
}

func (l Layer) CliPrintInput() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ Layer label[%s] bias[%s] nodes[%s]",
		l.Label.CliString(),
		l.Bias.Value.CliString(),
		u_cli.PrintPadLeft(4, l.Nodes.CliLength()),
	))
	l.Nodes.CliPrintInput()
}

func (l Layer) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ Layer label[%s] bias[%s] nodes[%s]",
		l.Label.CliString(),
		l.Bias.Value.CliString(),
		u_cli.PrintPadLeft(4, l.Nodes.CliLength()),
	))
	l.Nodes.CliPrint()
}

func (l Layer) Compute() {
	l.Nodes.Compute()
}
