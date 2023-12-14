package net_02_type

import (
	"math"
	"nerk-core/src/common/utility/u_color"
)

// https://stats.stackexchange.com/questions/333394/what-is-the-derivative-of-the-relu-activation-function

const ActivatorTypeRelu ActivatorType = "relu"

func ActivatorRegisterRelu() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:  ActivatorTypeRelu,
		Color: u_color.ColorGreen,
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
	return Value(math.Max(0, in.Float64()))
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
