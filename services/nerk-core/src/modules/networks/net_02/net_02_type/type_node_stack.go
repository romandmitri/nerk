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

func (s NodeStack) ComputeDeltas() {
	// TODO: reidenzon - Finish me!
	//for _, matrix := range s {
	//	for _, vector := range matrix {
	//		for _, node := range vector {
	//			node.Delta = 0
	//			for _, edge := range node.Outputs {
	//				n1 := edge.Input // = node
	//				n2 := edge.Output
	//				if edge.Weight == nil || n2.Activator == nil {
	//					node.Delta += n1.Value - n2.Value
	//				} else {
	//					node.Delta += Value(*edge.Weight) + n2.Delta*node.Activator.Deactivate(node.Value)
	//				}
	//			}
	//		}
	//	}
	//}
}

func (s NodeStack) ComputeWeights() {
	// TODO: reidenzon - Finish me!
	//for _, matrix := range s {
	//	for _, vector := range matrix {
	//		for _, node := range vector {
	//			node.Delta = 0
	//			for _, edge := range node.Inputs {
	//				if edge.Weight != nil {
	//					*edge.Weight += Weight(-0.01 * edge.Input.Value * edge.Output.Delta)
	//				}
	//			}
	//		}
	//	}
	//}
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
