package mnist_v3

import (
	"nerk-core/src/common/utility/u_float"
	"nerk-core/src/modules/networks/class_v2"
)

type EncoderCsv struct {
	Width  int
	Height int
}

func (e *EncoderCsv) Encode(row []string) *class_v2.Instance {
	stack := class_v2.ValueStack{}
	matrix := class_v2.ValueMatrixNew(e.Width, e.Height)
	for y := 0; y < e.Height; y++ {
		for x := 0; x < e.Width; x++ {
			v := row[1+y*e.Width+x]
			matrix[x][y] = class_v2.Value(u_float.StringFrom(v) / 255.0)
		}
	}
	stack.Append(matrix)
	return &class_v2.Instance{
		Label:  class_v2.Label(row[0]),
		Values: stack,
	}
}
