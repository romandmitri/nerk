package mnist_02

import (
	"math"
	"nerk-core/src/common/utility/u_color"
)

const ActivatorTypeSoftmax ActivatorType = "softmax"

func ActivatorRegisterSoftmax() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:  ActivatorTypeSoftmax,
		Color: u_color.ColorCyan,
		Import: func() Activator {
			return &ActivatorSoftmax{}
		},
	})
}

type ActivatorSoftmax struct{}

func (a *ActivatorSoftmax) ActivateLayer(in *Layer) {
	sum := Value(0)
	for _, matrix := range in.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = node.Activator.ActivateValue(node.Value)
				sum += node.Value
			}
		}
	}
	for _, matrix := range in.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value /= sum
			}
		}
	}
}

func (a *ActivatorSoftmax) ActivateValue(in Value) Value {
	return Value(math.Exp(in.Float64()))
}

func (a *ActivatorSoftmax) DeactivateValue(in Value) Value {
	// https://www.mldawn.com/the-derivative-of-softmaxz-function-w-r-t-z/
	// https://eli.thegreenplace.net/2016/the-softmax-function-and-its-derivative/
	// https://towardsdatascience.com/derivative-of-the-softmax-function-and-the-categorical-cross-entropy-loss-ffceefc081d1
	// TODO: reidenzon - Implement this correctly!!!
	return in * (1 - in)
	//return in
}

func (a *ActivatorSoftmax) Type() ActivatorType {
	return ActivatorTypeSoftmax
}
