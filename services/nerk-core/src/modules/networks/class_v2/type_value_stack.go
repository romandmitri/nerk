package class_v2

type ValueStack []ValueMatrix

func ValueStackNew(depth, width, height int) ValueStack {
	stack := make(ValueStack, depth)
	for d := 0; d < depth; d++ {
		stack[d] = make(ValueMatrix, width)
		for x := 0; x < width; x++ {
			stack[d][x] = make(ValueVector, height)
			for y := 0; y < height; y++ {
				stack[d][x][y] = Value(.5)
			}
		}
	}
	return stack
}

func (s *ValueStack) Append(in ValueMatrix) {
	*s = append(*s, in)
}

func (s ValueStack) Depth() int {
	return len(s)
}

func (s ValueStack) Height() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Height()
}

func (s ValueStack) Width() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Width()
}
