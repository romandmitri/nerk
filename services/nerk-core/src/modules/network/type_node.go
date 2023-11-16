package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type Node struct {
	Index int

	Label Label

	LayerPrevious *Layer
	Layer         *Layer
	LayerNext     *Layer

	EdgesPrevious EdgeList
	EdgesNext     EdgeList

	Activator Activator

	Value Value
	Delta Value
}

type NodeNewInstruction struct {
	Index int

	Label Label

	LayerPrevious *Layer
	Layer         *Layer

	Activator Activator
	Value     Value
}

func NodeNew(in NodeNewInstruction) *Node {
	node := &Node{
		Index: in.Index,

		Label: in.Label,

		LayerPrevious: in.LayerPrevious,
		Layer:         in.Layer,

		EdgesNext: EdgeList{},

		Activator: in.Activator,
		Value:     in.Value,
	}
	node.EdgesPrevious = EdgeListNew(EdgeListNewInstruction{
		LayerPrevious: in.LayerPrevious,
		NodeNext:      node,
	})
	return node
}

func (n Node) CliPrintInput() {
	//u_cli.PrintOut(fmt.Sprintf("%s ", n.Value.CliString()))
	u_cli.PrintOut(n.Value.CliPixel())
}

func (n Node) CliPrintHidden() {
	u_cli.Print(fmt.Sprintf("      ↳ Node... i[%s] label[%s] act[%s] v[%s] d[%s]",
		u_cli.PrintPadLeft(4, u_color.CliYellow(fmt.Sprintf("%d", n.Index))),
		u_cli.PrintPadRight(4, n.Label.CliString()),
		n.Activator.CliString(), // u_cli.PrintPadRight(8, n.Activator.CliString()),
		u_cli.PrintPadLeft(5, n.Value.CliString()),
		u_cli.PrintPadLeft(5, n.Delta.CliString()),
	))
	length := len(n.EdgesPrevious)
	if length > 0 {
		count := 0
		limit := 128
		u_cli.PrintOut(" = [ ")
		for i, edge := range n.EdgesPrevious {
			if length >= limit {
				if i <= 400 {
					continue
				}
			}
			if count >= limit {
				u_cli.PrintOut("...")
				break
			}
			if count == 0 {
				u_cli.PrintOut("...")
			}
			u_cli.PrintOut(edge.Weight.CliPixel())
			count++
		}
	}
	u_cli.PrintEnd(" ]")
}

func (n Node) CliPrintOutput() {
	nodeTruth := n.LayerNext.Nodes[n.Index]
	u_cli.Print(fmt.Sprintf("      ↳ Node... index[%s] label[%s] activator[%s] value[%s] - truth[%s] = delta[%s]",
		u_cli.PrintPadLeft(4, u_color.CliYellow(fmt.Sprintf("%d", n.Index))),
		u_cli.PrintPadRight(4, n.Label.CliString()),
		n.Activator.CliString(), // u_cli.PrintPadRight(8, n.Activator.CliString()),
		u_cli.PrintPadLeft(5, n.Value.CliString()),
		u_cli.PrintPadLeft(5, nodeTruth.Value.CliString()),
		u_cli.PrintPadLeft(5, n.Delta.CliString()),
	))
	u_cli.PrintOut(" <= [ ")
	for _, edge := range n.EdgesPrevious {
		u_cli.PrintOut(edge.Weight.CliPixel())
	}
	u_cli.PrintEnd(" ]")
}

func (n Node) CliPrintTruth() {
	u_cli.PrintLn(fmt.Sprintf("      ↳ Node... i[%s] label[%s] v[%s]",
		u_cli.PrintPadLeft(4, u_color.CliYellow(fmt.Sprintf("%d", n.Index))),
		u_cli.PrintPadRight(4, n.Label.CliString()),
		u_cli.PrintPadLeft(5, n.Value.CliString()),
	))
}

func (n *Node) ComputeDelta() {
	value := Value(0)
	for _, edgeNext := range n.EdgesNext {
		value += edgeNext.NodeNext.Value
		//value += n.Value * Value(edgeNext.Weight) * n.Activator.Deactivate(edgeNext.NodeNext.Value)
	}
	n.Delta = n.Value - value
}

func (n *Node) ComputeValue() {
	// https://developers.google.com/machine-learning/glossary#weighted_sum
	value := n.EdgesPrevious.ComputeValue()
	n.Value = n.Activator.Activate(value)
}

func (n *Node) ComputeWeights() {
	n.EdgesPrevious.ComputeWeights()
}
