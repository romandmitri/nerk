package class_v2

import (
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_guid"
)

type Node struct {
	Guid  u_guid.GUID
	Label Label

	IsBias bool

	Activator Activator

	Delta Value
	Value Value

	Inputs  EdgeList
	Outputs EdgeList
}

func NodeBias() *Node {
	return &Node{
		Guid:   u_guid.NewShort(),
		Label:  "bias",
		IsBias: true,
		Value:  1,
	}
}

func (n *Node) ConnectImport(network *Network, in *ExportNode) {
	for nodeGuid, weightGuid := range in.Inputs {
		node := network.Nodes.GetGenerateBias(nodeGuid)
		weight := network.Weights.Get(weightGuid)
		n.ConnectInput(node, weight)
	}
}

func (n *Node) ConnectInput(in *Node, w *Weight) {
	e := &Edge{
		Weight: w,
		Input:  in,
		Output: n,
	}
	n.Inputs.Append(e)
	in.Outputs.Append(e)
}

func (n *Node) ConnectPatch(nMatrix NodeMatrix, wMatrix WeightMatrix) {
	xMax := nMatrix.Width()
	yMax := nMatrix.Height()
	for x := 0; x < xMax; x++ {
		for y := 0; y < yMax; y++ {
			node := nMatrix[x][y]
			weight := wMatrix[x][y]
			n.ConnectInput(node, weight)
		}
	}
}

func (n *Node) Export() *ExportNode {
	node := &ExportNode{
		Guid:   n.Guid,
		IsBias: n.IsBias,
		Inputs: n.Inputs.Export(),
	}
	return node
}

func (n *Node) PrintPixel() {
	u_cli.PrintOut(n.Value.CliPixel())
	//u_cli.PrintOut(n.Value.CliString(1))
}
