package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_int"
	"nerk-core/src/common/utility/u_progress"
)

type NodeMatrix []NodeVector

func (m *NodeMatrix) Append(in NodeVector) {
	*m = append(*m, in)
}

func (m NodeMatrix) ApplyValues(in ValueMatrix, padding int) {
	for x, yList := range in {
		for y, value := range yList {
			node := m[x+padding][y+padding]
			node.Value = value
		}
	}
}

func (m NodeMatrix) EdgeCount() int {
	count := 0
	for _, v := range m {
		count += v.EdgeCount()
	}
	return count
}

func (m NodeMatrix) Height() int {
	if m.Width() == 0 {
		return 0
	}
	return len(m[0])
}

func (m NodeMatrix) NodePatch(xStart, yStart, width, height int) NodeMatrix {
	matrix := NodeMatrix{}
	xMax := xStart + width
	yMax := yStart + height
	for x := xStart; x < xMax; x++ {
		mX := NodeVector{}
		for y := yStart; y < yMax; y++ {
			node := m[x][y]
			mX.Append(node)
		}
		matrix.Append(mX)
	}
	return matrix
}

func (m NodeMatrix) PrintPixels(p *u_progress.Progress) {
	u_cli.PrintLn(fmt.Sprintf("  ↳ %s NodeMatrix... edges[%s] shape[%s]",
		p.CliTo(),
		Shape(u_int.GetHuman(m.EdgeCount())).Cli(),
		m.Shape().Cli(),
	))
	xMax := m.Width()
	yMax := m.Height()
	yMaxLen := len(fmt.Sprintf("%d", yMax-1))
	for y := 0; y < yMax; y++ {
		u_cli.Print(fmt.Sprintf("    ↳ %s [",
			u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
		))
		for x := 0; x < xMax; x++ {
			node := m[x][y]
			node.PrintPixel()
		}
		u_cli.PrintEnd("]")
	}
}

func (m NodeMatrix) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d",
		m.Width(),
		m.Height(),
	))
}

func (m NodeMatrix) Width() int {
	return len(m)
}
