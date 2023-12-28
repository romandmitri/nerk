package class_v2

type ValueMatrix []ValueVector

func ValueMatrixNew(width int, height int) ValueMatrix {
	m := make(ValueMatrix, width)
	for x := 0; x < width; x++ {
		m[x] = make(ValueVector, height)
	}
	return m
}

func (m *ValueMatrix) Append(in ValueVector) {
	*m = append(*m, in)
}

func (m ValueMatrix) Height() int {
	if m.Width() == 0 {
		return 0
	}
	return len(m[0])
}

func (m ValueMatrix) Width() int {
	return len(m)
}
