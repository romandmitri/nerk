package cifar10_v1

import (
	_ "image/png"
	"math"
	"nerk-core/src/modules/networks/class_v2"
)

type EncoderBinary struct {
	Labels class_v2.LabelList

	Width  int
	Height int
}

func (e *EncoderBinary) Encode(label byte, red []byte, green []byte, blue []byte) *class_v2.Instance {

	// https://www.cs.toronto.edu/~kriz/cifar.html

	vMax := math.Pow(2, 8) - 1 // 8bit

	stack := class_v2.ValueStack{
		class_v2.ValueMatrixNew(e.Width, e.Height),
		class_v2.ValueMatrixNew(e.Width, e.Height),
		class_v2.ValueMatrixNew(e.Width, e.Height),
	}

	for y := 0; y < e.Height; y++ {
		for x := 0; x < e.Width; x++ {
			p := y*e.Width + x
			stack[0][x][y] = class_v2.Value(float64(red[p]) / vMax)
			stack[1][x][y] = class_v2.Value(float64(green[p]) / vMax)
			stack[2][x][y] = class_v2.Value(float64(blue[p]) / vMax)
		}
	}

	return &class_v2.Instance{
		Label:  e.Labels[label],
		Values: stack,
	}
}
