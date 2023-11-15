package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type Node struct {
	Label Label

	PreviousLayer *Layer
	PreviousEdges EdgeList

	Value Value
}

type NodeNewInstruction struct {
	Label Label

	PreviousLayer *Layer

	Value Value
}

func NodeNew(in NodeNewInstruction) *Node {
	return &Node{
		Label: in.Label,

		PreviousLayer: in.PreviousLayer,
		PreviousEdges: EdgeListNew(in.PreviousLayer),

		Value: in.Value,
	}
}

func (n Node) CliPrint(index int) {
	u_cli.Print(fmt.Sprintf("      ↳ Node... index[%s] label[%s] value[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", index)),
		n.Label.CliString(),
		n.Value.CliString(),
	))
	if n.PreviousLayer != nil {
		u_cli.PrintOut(" = [")
		for i, edge := range n.PreviousEdges {
			if i >= 10 {
				u_cli.PrintOut("] ...")
				break
			}
			u_cli.PrintOut(fmt.Sprintf("%s ",
				//u_cli.PrintPadLeft(5, edge.PreviousNode.Value.CliString()),
				u_cli.PrintPadLeft(5, edge.Weight.CliString()),
			))
		}
	}
	u_cli.PrintEnd("")
}
