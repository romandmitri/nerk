package net_02_type

import "nerk-core/src/common/utility/u_cli"

type Node struct {
	Layer *Layer

	Label Label

	Value     Value
	Activator Activator

	Inputs  EdgeList
	Outputs EdgeList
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
	u_cli.PrintOut(n.Value.CliPixel())
	//u_cli.PrintOut(n.Value.CliString())
}
