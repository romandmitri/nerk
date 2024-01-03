package class_v2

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

// Deprecated: TODO: reidenzon - Benchmarks show nested loops are faster in NodeStack.ApplyValues method.
func (m NodeMatrix) ApplyValues(in ValueMatrix, padding int) {
	for x, yList := range in {
		for y, value := range yList {
			node := m[x+padding][y+padding]
			node.Value = value
		}
	}
}

func (m NodeMatrix) EdgeMap() EdgeMap {
	ec := EdgeMap{}
	for _, vector := range m {
		ec.Merge(vector.EdgeMap())
	}
	return ec
}

func (m NodeMatrix) Export() ExportNodeMatrix {
	matrix := ExportNodeMatrix{}
	for _, vector := range m {
		matrix.Append(vector.Export())
	}
	return matrix
}

func (m NodeMatrix) Height() int {
	if m.Width() == 0 {
		return 0
	}
	return len(m[0])
}

func (m NodeMatrix) NodePatch(xStart, yStart, width, height int) NodeMatrix {
	matrix := NodeMatrix{}
	xMax := u_int.Min(m.Width(), xStart+width)
	yMax := u_int.Min(m.Height(), yStart+height)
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
		m.EdgeMap().Shape().Cli(),
		m.Shape().Cli(),
	))
	xMax := m.Width()
	yMax := m.Height()
	yMaxLen := len(fmt.Sprintf("%d", yMax-1))
	printer := &ValuePrinter{}
	for y := 0; y < yMax; y++ {
		u_cli.Print(fmt.Sprintf("    ↳ %s [",
			u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
		))
		for x := 0; x < xMax; x++ {
			node := m[x][y]
			printer.Print(node.Value)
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
