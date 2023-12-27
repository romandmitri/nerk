package mnist_01_type

import (
	"math"
	"nerk-core/src/common/utility/u_color"
)

// https://paperswithcode.com/method/tanh-activation
// https://insideaiml.com/blog/TanhActivation-Function-1032

const ActivatorTypeTanh ActivatorType = "tanh"

// ActivatorTanh implements Activator interface.
type ActivatorTanh struct{}

func init() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:      ActivatorTypeTanh,
		Color:     u_color.ColorCyan,
		Activator: &ActivatorTanh{},
	})
}

func (a *ActivatorTanh) Activate(in Value) Value {
	x := in.Float64()
	e1 := math.Exp(x)
	e2 := math.Exp(2)
	y := (e1 - e2) / (e1 + e2)
	return Value(y)
}

func (a *ActivatorTanh) ActivateNodes(nl NodeList) {
	for _, node := range nl {
		node.ValueNormal = a.Activate(node.ValueRaw)
	}
}

func (a *ActivatorTanh) Type() ActivatorType {
	return ActivatorTypeTanh
}

func (a *ActivatorTanh) Deactivate(in Value) Value {
	//x := in.Float64()
	x := a.Activate(in).Float64()
	v := 1 - math.Pow(x, 2)
	return Value(v)
}
