package net_02_type

import "nerk-core/src/common/utility/u_cli"

type Node struct {
	Label Label

	Activator Activator

	Delta Value
	Value Value

	Inputs  EdgeList
	Outputs EdgeList
}

func NodeBias() *Node {
	return &Node{
		Label: "bias",
		Value: 1,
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

func (n *Node) PrintPixel() {
	//u_cli.PrintOut(n.Value.CliPixel())
	u_cli.PrintOut(n.Value.CliString())
}
