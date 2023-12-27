package mnist_02

import (
	"nerk-core/src/common/utility/u_color"
)

// https://stats.stackexchange.com/questions/333394/what-is-the-derivative-of-the-relu-activation-function

const ActivatorTypeRelu ActivatorType = "relu"

func ActivatorRegisterRelu() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:  ActivatorTypeRelu,
		Color: u_color.ColorGreen,
		Import: func() Activator {
			return &ActivatorRelu{}
		},
	})
}

type ActivatorRelu struct{}

func (a *ActivatorRelu) ActivateLayer(in *Layer) {
	for _, matrix := range in.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = a.ActivateValue(node.Value)
			}
		}
	}
}

func (a *ActivatorRelu) ActivateValue(in Value) Value {
	if in <= 0 {
		return 0
	}
	return in
}

func (a *ActivatorRelu) DeactivateValue(in Value) Value {
	if in <= 0 {
		return 0
	}
	return 1
}

func (a *ActivatorRelu) Type() ActivatorType {
	return ActivatorTypeRelu
}
