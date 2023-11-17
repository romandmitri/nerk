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

	ValueRaw    Value
	ValueNormal Value

	DeltaNormal Value
}

type NodeNewInstruction struct {
	Index int

	Label Label

	LayerPrevious *Layer
	Layer         *Layer

	IsEdgesPrevious bool

	Activator Activator
	Value     Value
}

func NodeNew(in NodeNewInstruction) *Node {
	node := &Node{
		Index: in.Index,

		Label: in.Label,

		LayerPrevious: in.LayerPrevious,
		Layer:         in.Layer,

		EdgesPrevious: EdgeList{},
		EdgesNext:     EdgeList{},

		Activator: in.Activator,

		ValueRaw:    in.Value,
		ValueNormal: in.Value,
	}
	if in.IsEdgesPrevious {
		node.EdgesPrevious = EdgeListNew(EdgeListNewInstruction{
			LayerPrevious: in.LayerPrevious,
			NodeNext:      node,
		})
	}
	return node
}

func (n Node) CliPrintInput() {
	//u_cli.PrintOut(fmt.Sprintf("%s ", n.Value.CliString()))
	u_cli.PrintOut(n.ValueNormal.CliPixel())
}

func (n Node) CliPrintBias() {
	u_cli.PrintLn(fmt.Sprintf("      ↳ Bias... ep[%s] en[%s] vn[%s] d[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", len(n.EdgesPrevious))),
		u_color.CliYellow(fmt.Sprintf("%d", len(n.EdgesNext))),
		n.ValueRaw.CliString(),
		n.DeltaNormal.CliString(),
	))
}

func (n Node) CliPrintHidden() {
	u_cli.Print(fmt.Sprintf("      ↳ Node... i[%s] ep[%s] en[%s] a[%s] vr[%s] vn[%s] d[%s]",
		u_cli.PrintPadLeft(2, u_color.CliYellow(fmt.Sprintf("%d", n.Index))),
		u_color.CliYellow(fmt.Sprintf("%d", len(n.EdgesPrevious))),
		u_color.CliYellow(fmt.Sprintf("%d", len(n.EdgesNext))),
		n.Activator.CliString(),
		u_cli.PrintPadLeft(8, n.ValueRaw.CliString()),
		u_cli.PrintPadLeft(5, n.ValueNormal.CliString()),
		u_cli.PrintPadLeft(5, n.DeltaNormal.CliString()),
	))
	length := len(n.EdgesPrevious)
	if length > 0 {
		count := 0
		limit := 96
		u_cli.PrintOut(" <= [ ")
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
	nTruth := n.LayerNext.Nodes[n.Index]
	u_cli.Print(fmt.Sprintf("      ↳ Node... index[%s] label[%s] ep[%s] en[%s] a[%s] vr[%s] vn[%s] - tr[%s] = d[%s]",
		u_cli.PrintPadLeft(2, u_color.CliYellow(fmt.Sprintf("%d", n.Index))),
		u_cli.PrintPadRight(2, n.Label.CliString()),
		u_color.CliYellow(fmt.Sprintf("%d", len(n.EdgesPrevious))),
		u_color.CliYellow(fmt.Sprintf("%d", len(n.EdgesNext))),
		n.Activator.CliString(),
		u_cli.PrintPadLeft(5, n.ValueRaw.CliString()),
		u_cli.PrintPadLeft(5, n.ValueNormal.CliString()),
		u_cli.PrintPadLeft(5, nTruth.ValueNormal.CliString()),
		u_cli.PrintPadLeft(5, n.DeltaNormal.CliString()),
	))
	u_cli.PrintOut(" <= [ ")
	for _, edge := range n.EdgesPrevious {
		u_cli.PrintOut(edge.Weight.CliPixel())
	}
	u_cli.PrintEnd(" ]")
}

func (n Node) CliPrintTruth() {
	u_cli.PrintLn(fmt.Sprintf("      ↳ Node... i[%s] label[%s] vr[%s]",
		u_cli.PrintPadLeft(4, u_color.CliYellow(fmt.Sprintf("%d", n.Index))),
		u_cli.PrintPadRight(4, n.Label.CliString()),
		u_cli.PrintPadLeft(5, n.ValueNormal.CliString()),
	))
}

func (n *Node) ComputeDelta() {
	if n.Layer.Type == LayerTypeOutput {
		nTruth := n.EdgesNext[0].NodeNext
		n.DeltaNormal = n.ValueNormal - nTruth.ValueNormal
		return
	}
	n.DeltaNormal = 0
	for _, e := range n.EdgesNext {
		n1 := e.NodePrevious
		n2 := e.NodeNext
		n.DeltaNormal += Value(e.Weight) * n2.DeltaNormal * n2.Activator.Deactivate(n1.ValueNormal)
	}
}

func (n *Node) ComputeValue() {
	// https://developers.google.com/machine-learning/glossary#weighted_sum
	n.ValueRaw = n.EdgesPrevious.ComputeValueRaw()
	n.ValueNormal = n.Activator.Activate(n.ValueRaw)
}

func (n *Node) ComputeWeights() {
	n.EdgesPrevious.ComputeWeights()
}
