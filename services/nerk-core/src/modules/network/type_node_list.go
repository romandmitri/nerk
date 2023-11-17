package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type NodeList []*Node

type NodeListNewInstruction struct {
	LayerPrevious *Layer
	Layer         *Layer

	NodeLabels LabelList
	Activator  Activator
}

func NodeListNew(in NodeListNewInstruction) NodeList {
	nodeList := make(NodeList, 0, len(in.NodeLabels))
	for i, label := range in.NodeLabels {
		nodeList.Append(NodeNew(NodeNewInstruction{
			Index:           i,
			Label:           label,
			LayerPrevious:   in.LayerPrevious,
			Layer:           in.Layer,
			IsEdgesPrevious: true,
			Activator:       in.Activator,
		}))
	}
	return nodeList
}

func (nl *NodeList) Append(in *Node) {
	*nl = append(*nl, in)
}

func (nl NodeList) ApplyValues(valueList ValueList) {
	for i, node := range nl {
		node.ValueNormal = valueList[i]
	}
}

func (nl NodeList) CliLength() string {
	return u_color.CliYellow(fmt.Sprintf("%d", len(nl)))
}

func (nl NodeList) CliPrintInput() {
	// TODO: reidenzon - Do NOT hardcode 28x28 this!
	for i, node := range nl {
		if i%28 == 0 {
			u_cli.Print(fmt.Sprintf("      ↳ ["))
		}
		node.CliPrintInput()
		if (i+1)%28 == 0 && i > 0 {
			u_cli.PrintEnd("]")
		}
	}
}

func (nl NodeList) CliPrintHidden() {
	for _, node := range nl {
		node.CliPrintHidden()
	}
}

func (nl NodeList) CliPrintOutput() {
	for _, node := range nl {
		node.CliPrintOutput()
	}
}

func (nl NodeList) ComputeDeltas() {
	for _, node := range nl {
		node.ComputeDelta()
	}
}

func (nl NodeList) ComputeValues() {
	for _, node := range nl {
		node.ComputeValue()
	}
}

func (nl NodeList) ComputeWeights() {
	for _, node := range nl {
		node.ComputeWeights()
	}
}

func (nl NodeList) LayerNextSet(in *Layer) {
	for _, node := range nl {
		node.LayerNext = in
	}
}

func (nl NodeList) NodeWithMaxValue() *Node {
	var node *Node
	for _, n := range nl {
		if node == nil || n.ValueNormal > node.ValueNormal {
			node = n
		}
	}
	return node
}

func (nl NodeList) Values() ValueList {
	valueList := make(ValueList, 0, len(nl))
	for _, node := range nl {
		valueList.Append(node.ValueNormal)
	}
	return valueList
}
