package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type NodeList []*Node

type NodeListNewInstruction struct {
	PreviousLayer *Layer
	NodeLabels    LabelList
}

func NodeListNew(in NodeListNewInstruction) NodeList {
	nodeList := make(NodeList, 0, len(in.NodeLabels))
	for _, label := range in.NodeLabels {
		nodeList.Append(NodeNew(NodeNewInstruction{
			Label:         label,
			PreviousLayer: in.PreviousLayer,
		}))
	}
	return nodeList
}

func (nl *NodeList) Append(in *Node) {
	*nl = append(*nl, in)
}

func (nl NodeList) CliLength() string {
	return u_color.CliYellow(fmt.Sprintf("%d", len(nl)))
}

func (nl NodeList) CliPrint() {
	//u_cli.PrintLn(fmt.Sprintf("    ↳ Nodes... length[%s]",
	//	nl.CliLength(),
	//))
	for i, node := range nl {
		if i >= 10 {
			u_cli.PrintLn(fmt.Sprintf("      ↳ Node..."))
			break
		}
		node.CliPrint(i)
	}
}
