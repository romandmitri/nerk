package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_progress"
)

type WeightStack []WeightMatrix

func (s *WeightStack) Append(in WeightMatrix) {
	*s = append(*s, in)
}

func (s WeightStack) Depth() int {
	return len(s)
}

func (s WeightStack) Height() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Height()
}

func (s WeightStack) Print() {
	u_cli.PrintLn(fmt.Sprintf("    ↳ WeightStack... depth[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", s.Depth())),
	))
	p := u_progress.ProgressNew(s.Depth())
	for _, m := range s {
		p.Increment()
		m.PrintPixels(p)
	}
}

func (s WeightStack) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d x%d",
		s.Width(),
		s.Height(),
		s.Depth(),
	))
}

func (s WeightStack) Width() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Width()
}
