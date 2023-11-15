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

func (nl NodeList) Apply(in *Instance) {
	//for i, value := range in.Features {
	//	node := nl[i]
	//	node.Value = value
	//}
	for i, node := range nl {
		node.Value = in.Features[i]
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
	//u_cli.PrintLn(fmt.Sprintf("    ↳ Nodes... length[%s]",
	//	nl.CliLength(),
	//))
	for i, node := range nl {
		//if i >= 10 {
		//	u_cli.PrintLn(fmt.Sprintf("      ↳ Node..."))
		//	break
		//}
		node.CliPrint(i)
	}
}

func (nl NodeList) Compute() {
	for _, node := range nl {
		node.Compute()
	}
}
