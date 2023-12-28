package class_v2

type ValueStack []ValueMatrix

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
