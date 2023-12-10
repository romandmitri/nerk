package net_02_type

import "nerk-core/src/common/utility/u_float"

type ValueMatrix [][]Value

type ValueMatrixInstruction struct {
	Width  int
	Height int
}

func ValueMatrixNew(width, height int, vList []string) ValueMatrix {
	m := make(ValueMatrix, width)
	for x := 0; x < width; x++ {
		m[x] = make([]Value, height)
		for y := 0; y < height; y++ {
			v := vList[x*width+y]
			m[x][y] = Value(u_float.StringFrom(v))
		}
	}
	return m
}
