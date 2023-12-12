package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_progress"
)

type NodeMatrixStack []NodeMatrix

func (s *NodeMatrixStack) Append(in NodeMatrix) {
	*s = append(*s, in)
}

func (s NodeMatrixStack) ApplyValues(in ValueMatrix, padding int) {
	// TODO: reidenzon - Argument should be ValueMatrixStack.
	// TODO: reidenzon - Do NOT assume depth=1 in the stack.
	s[0].ApplyValues(in, padding)
}

func (s NodeMatrixStack) Depth() int {
	return len(s)
}

func (s NodeMatrixStack) EdgeCount() int {
	count := 0
	for _, m := range s {
		count += m.EdgeCount()
	}
	return count
}

func (s NodeMatrixStack) Height() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Height()
}

func (s NodeMatrixStack) Print() {
	u_cli.PrintLn(fmt.Sprintf("↳ NodeStack... depth[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", s.Depth())),
	))
	p := u_progress.ProgressNew(s.Depth())
	for _, m := range s {
		p.Increment()
		m.PrintPixels(p)
	}
}

func (s NodeMatrixStack) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d x%d",
		s.Width(),
		s.Height(),
		s.Depth(),
	))
}

func (s NodeMatrixStack) Width() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Width()
}
