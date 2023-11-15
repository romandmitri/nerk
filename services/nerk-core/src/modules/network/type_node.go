package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/modules/network/network_activator"
	"nerk-core/src/modules/network/network_type"
)

type Node struct {
	Label Label

	PreviousLayer *Layer
	PreviousEdges EdgeList

	Activator network_activator.Activator
	Value     network_type.Value
}

type NodeNewInstruction struct {
	Label Label

	PreviousLayer *Layer

	Activator network_activator.Activator
	Value     network_type.Value
}

func NodeNew(in NodeNewInstruction) *Node {
	return &Node{
		Label: in.Label,

		PreviousLayer: in.PreviousLayer,
		PreviousEdges: EdgeListNew(in.PreviousLayer),

		Activator: in.Activator,
		Value:     in.Value,
	}
}

func (n Node) CliPrintInput() {
	u_cli.PrintOut(n.Value.CliPixel())
}

func (n Node) CliPrint(index int) {
	u_cli.Print(fmt.Sprintf("      ↳ Node... i[%s] label[%s] act[%s] v[%s]",
		u_cli.PrintPadLeft(4, u_color.CliYellow(fmt.Sprintf("%d", index))),
		u_cli.PrintPadRight(4, n.Label.CliString()),
		n.Activator.CliString(), // u_cli.PrintPadRight(8, n.Activator.CliString()),
		u_cli.PrintPadLeft(5, n.Value.CliString()),
	))
	if n.PreviousLayer != nil {
		u_cli.PrintOut(" = [")
		for i, edge := range n.PreviousEdges {
			if i >= 96 {
				u_cli.PrintOut("...")
				break
			}
			u_cli.PrintOut(edge.Weight.CliPixel())
		}
	}
	u_cli.PrintEnd(" ]")
}

func (n Node) CliPrintTruth(index int) {
	u_cli.PrintLn(fmt.Sprintf("      ↳ Node... i[%s] label[%s] v[%s]",
		u_cli.PrintPadLeft(4, u_color.CliYellow(fmt.Sprintf("%d", index))),
		u_cli.PrintPadRight(4, n.Label.CliString()),
		u_cli.PrintPadLeft(5, n.Value.CliString()),
	))
}

func (n *Node) Compute() {
	// https://developers.google.com/machine-learning/glossary#weighted_sum
	weightedSum := n.PreviousEdges.Compute()
	n.Value = n.Activator.Activate(weightedSum)
}
