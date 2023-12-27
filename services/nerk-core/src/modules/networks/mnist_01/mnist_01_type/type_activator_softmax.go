package mnist_01_type

import (
	"math"
	"nerk-core/src/common/utility/u_color"
)

const ActivatorTypeSoftmax ActivatorType = "softmax"

type ActivatorSoftmax struct{}

func init() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:      ActivatorTypeSoftmax,
		Color:     u_color.ColorCyan,
		Activator: &ActivatorSoftmax{},
	})
}

func (a *ActivatorSoftmax) Activate(in Value) Value {
	x := in.Float64()
	y := math.Exp(x)
	return Value(y)
}

func (a *ActivatorSoftmax) ActivateNodes(nl NodeList) {
	sum := Value(0)
	for _, node := range nl {
		node.ValueNormal = a.Activate(node.ValueRaw)
		sum += node.ValueNormal
	}
	for _, node := range nl {
		node.ValueNormal /= sum
	}
}

func (a *ActivatorSoftmax) Type() ActivatorType {
	return ActivatorTypeSoftmax
}

func (a *ActivatorSoftmax) Deactivate(in Value) Value {
	// https://www.mldawn.com/the-derivative-of-softmaxz-function-w-r-t-z/
	// https://eli.thegreenplace.net/2016/the-softmax-function-and-its-derivative/
	// https://towardsdatascience.com/derivative-of-the-softmax-function-and-the-categorical-cross-entropy-loss-ffceefc081d1
	// TODO: reidenzon - Implement this correctly!!!
	return in * (1 - in)
	//return in
}
