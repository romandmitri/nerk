package class_v2

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
)

type NodeStack []NodeMatrix

func NodeStackNew(depth, width, height int) NodeStack {
	stack := make(NodeStack, depth)
	for d := 0; d < depth; d++ {
		stack[d] = make(NodeMatrix, width)
		for x := 0; x < width; x++ {
			stack[d][x] = make(NodeVector, height)
			for y := 0; y < height; y++ {
				stack[d][x][y] = &Node{
					Guid:  u_guid.NewShort(),
					Label: LabelNewPixel(x, y),
				}
			}
		}
	}
	return stack
}

func (s *NodeStack) Append(in NodeMatrix) {
	*s = append(*s, in)
}

func (s NodeStack) ApplyValues(in ValueStack, padding int) {
	dMax := s.Depth()
	if dMax != in.Depth() {
		u_error.Throw(fmt.Sprintf("NodeStack depth [%d] is NOT ValueStack depth [%d]", dMax, in.Depth()))
	}
	for d := 0; d < dMax; d++ {
		for x, yList := range in[d] {
			for y, value := range yList {
				s[d][x+padding][y+padding].Value = value
			}
		}
	}
}

func (s NodeStack) Depth() int {
	return len(s)
}

func (s NodeStack) EdgeMap() EdgeMap {
	ec := EdgeMap{}
	for _, m := range s {
		ec.Merge(m.EdgeMap())
	}
	return ec
}

func (s NodeStack) Export() ExportNodeStack {
	stack := ExportNodeStack{}
	for _, matrix := range s {
		stack.Append(matrix.Export())
	}
	return stack
}

func (s NodeStack) Height() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Height()
}

func (s NodeStack) Print(p *ValuePrinter) {
	u_cli.PrintLn(fmt.Sprintf("↳ NodeStack... depth[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", s.Depth())),
	))

	xMax := s.Width()
	yMax := s.Height()
	yMaxLen := len(fmt.Sprintf("%d", yMax-1))

	if p.IsRGB {
		for y := 0; y < yMax; y++ {
			u_cli.Print(fmt.Sprintf("  ↳ %s ",
				u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
			))
			u_cli.PrintOut("[")
			for x := 0; x < xMax; x++ {
				vR := s[0][x][y].Value
				vG := s[1][x][y].Value
				vB := s[2][x][y].Value
				p.PrintRGB(vR, vG, vB)
			}
			u_cli.PrintOut("] ")
			u_cli.PrintEnd("")
		}
		return
	}

	for y := 0; y < yMax; y++ {
		u_cli.Print(fmt.Sprintf("  ↳ %s ",
			u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
		))
		for d, matrix := range s {
			u_cli.PrintOut("[")
			for x := 0; x < xMax; x++ {
				node := matrix[x][y]
				p.PrintDepth(node.Value, d)
			}
			u_cli.PrintOut("] ")
		}
		u_cli.PrintEnd("")
	}
}

func (s NodeStack) PrintInput(p *ValuePrinter) {
	u_cli.PrintLn(fmt.Sprintf("↳ NodeStack... depth[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", s.Depth())),
	))

	xMax := s.Width()
	yMax := s.Height()
	yMaxLen := len(fmt.Sprintf("%d", yMax-1))

	if p.IsRGB {
		for y := 0; y < yMax; y++ {
			u_cli.Print(fmt.Sprintf("  ↳ %s ",
				u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
			))
			u_cli.PrintOut("[")
			for x := 0; x < xMax; x++ {
				vR := s[0][x][y].Inputs[0].Input.Value
				vG := s[1][x][y].Inputs[0].Input.Value
				vB := s[2][x][y].Inputs[0].Input.Value
				p.PrintRGB(vR, vG, vB)
			}
			u_cli.PrintOut("] ")
			u_cli.PrintEnd("")
		}
		return
	}

	for y := 0; y < yMax; y++ {
		u_cli.Print(fmt.Sprintf("  ↳ %s ",
			u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
		))
		for d, matrix := range s {
			u_cli.PrintOut("[")
			for x := 0; x < xMax; x++ {
				node := matrix[x][y].Inputs[0].Input
				p.PrintDepth(node.Value, d)
			}
			u_cli.PrintOut("] ")
		}
		u_cli.PrintEnd("")
	}
}

func (s NodeStack) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d x%d",
		s.Width(),
		s.Height(),
		s.Depth(),
	))
}

func (s NodeStack) WeightMap() WeightMap {
	wm := WeightMap{}
	for _, matrix := range s {
		for _, vector := range matrix {
			for _, node := range vector {
				for _, edge := range node.Inputs {
					wm.Append(edge.Weight)
				}
			}
		}
	}
	return wm
}

func (s NodeStack) Width() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Width()
}
