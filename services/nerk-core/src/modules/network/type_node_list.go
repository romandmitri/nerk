package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/modules/network/network_activator"
	"nerk-core/src/modules/network/network_type"
)

type NodeList []*Node

type NodeListNewInstruction struct {
	PreviousLayer *Layer
	NodeLabels    LabelList
	Activator     network_activator.Activator
}

func NodeListNew(in NodeListNewInstruction) NodeList {
	nodeList := make(NodeList, 0, len(in.NodeLabels))
	for _, label := range in.NodeLabels {
		nodeList.Append(NodeNew(NodeNewInstruction{
			Label:         label,
			PreviousLayer: in.PreviousLayer,
			Activator:     in.Activator,
		}))
	}
	return nodeList
}

func (nl *NodeList) Append(in *Node) {
	*nl = append(*nl, in)
}

func (nl NodeList) ApplyValues(valueList network_type.ValueList) {
	for i, node := range nl {
		node.Value = valueList[i]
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

func (nl NodeList) CliPrint() {
	for i, node := range nl {
		node.CliPrint(i)
	}
}

func (nl NodeList) CliPrintTruth() {
	for i, node := range nl {
		node.CliPrintTruth(i)
	}
}

func (nl NodeList) Compute() {
	for _, node := range nl {
		node.Compute()
	}
}
