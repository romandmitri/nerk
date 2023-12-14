package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_progress"
)

type NodeStack []NodeMatrix

func (s *NodeStack) Append(in NodeMatrix) {
	*s = append(*s, in)
}

func (s NodeStack) ApplyValues(in ValueMatrix, padding int) {
	// TODO: reidenzon - Argument should be ValueMatrixStack.
	// TODO: reidenzon - Do NOT assume depth=1 in the stack.
	s[0].ApplyValues(in, padding)
}

func (s NodeStack) Depth() int {
	return len(s)
}

func (s NodeStack) EdgeCounter() EdgeCounter {
	ec := EdgeCounter{}
	for _, m := range s {
		ec.Merge(m.EdgeCounter())
	}
	return ec
}

func (s NodeStack) Height() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Height()
}

func (s NodeStack) Print() {
	u_cli.PrintLn(fmt.Sprintf("↳ NodeStack... depth[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", s.Depth())),
	))
	p := u_progress.ProgressNew(s.Depth())
	for _, m := range s {
		p.Increment()
		m.PrintPixels(p)
	}
}

func (s NodeStack) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d x%d",
		s.Width(),
		s.Height(),
		s.Depth(),
	))
}

func (s NodeStack) WeightCounter() WeightCounter {
	wc := WeightCounter{}
	for _, matrix := range s {
		for _, vector := range matrix {
			for _, node := range vector {
				for _, edge := range node.Inputs {
					wc.Append(edge.Weight)
				}
			}
		}
	}
	return wc
}

func (s NodeStack) Width() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Width()
}
