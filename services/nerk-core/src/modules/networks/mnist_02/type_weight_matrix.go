package mnist_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_progress"
)

type WeightMatrix []WeightVector

func WeightMatrixNew(width int, height int, weight WeightGenerator) WeightMatrix {
	m := WeightMatrix{}
	for x := 0; x < width; x++ {
		m.Append(WeightVector{})
		for y := 0; y < height; y++ {
			m[x].Append(weight.New())
		}
	}
	return m
}

func (m *WeightMatrix) Append(in WeightVector) {
	*m = append(*m, in)
}

func (m WeightMatrix) Export() ExportWeightMatrix {
	matrix := ExportWeightMatrix{}
	for _, vector := range m {
		matrix.Append(vector.Export())
	}
	return matrix
}

func (m WeightMatrix) Height() int {
	if m.Width() == 0 {
		return 0
	}
	return len(m[0])
}

func (m WeightMatrix) PrintPixels(p *u_progress.Progress) {
	u_cli.PrintLn(fmt.Sprintf("      ↳ %s WeightMatrix... shape[%s]",
		p.CliTo(),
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
			weight := m[x][y]
			weight.PrintPixel()
		}
		u_cli.PrintEnd("]")
	}
}

func (m WeightMatrix) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d", m.Width(), m.Height()))
}

func (m WeightMatrix) Width() int {
	return len(m)
}
