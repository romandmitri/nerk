package net_02_type

import "nerk-core/src/common/utility/u_float"

type ValueMatrix [][]Value

type ValueMatrixInstruction struct {
	Width  int
	Height int
}

func ValueMatrixNew(width int, height int, vList []string, scale float64) ValueMatrix {
	m := make(ValueMatrix, width)
	for x := 0; x < width; x++ {
		m[x] = make([]Value, height)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			v := vList[y*width+x]
			m[x][y] = Value(u_float.StringFrom(v) * scale)
		}
	}
	return m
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
