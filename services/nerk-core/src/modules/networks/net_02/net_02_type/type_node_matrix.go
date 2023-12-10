package net_02_type

type NodeMatrix [][]*Node

type NodeMatrixInstruction struct {
	Layer *Layer

	Width   int
	Height  int
	Padding int
}

func NodeMatrixNew(in NodeMatrixInstruction) NodeMatrix {
	xMax := in.Width + in.Padding*2
	yMax := in.Height + in.Padding*2
	m := make(NodeMatrix, xMax)
	for x := 0; x < xMax; x++ {
		m[x] = make([]*Node, yMax)
		for y := 0; y < yMax; y++ {
			m[x][y] = NodeNew(NodeInstruction{
				Layer: in.Layer,
			})
		}
	}
	return m
}

func (m NodeMatrix) Height() int {
	if m.Width() == 0 {
		return 0
	}
	return len(m[0])
}

func (m NodeMatrix) Width() int {
	return len(m)
}
