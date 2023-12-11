package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_progress"
)

type WeightMatrixStack []WeightMatrix

func (s *WeightMatrixStack) Append(in WeightMatrix) {
	*s = append(*s, in)
}

func (s WeightMatrixStack) Depth() int {
	return len(s)
}

func (s WeightMatrixStack) Height() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Height()
}

func (s WeightMatrixStack) Print() {
	u_cli.PrintLn(fmt.Sprintf("    ↳ WeightStack... depth[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", s.Depth())),
	))
	p := u_progress.ProgressNew(s.Depth())
	for _, m := range s {
		p.Increment()
		m.PrintPixels(p)
	}
}

func (s WeightMatrixStack) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d x%d",
		s.Width(),
		s.Height(),
		s.Depth(),
	))
}

func (s WeightMatrixStack) Width() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Width()
}
