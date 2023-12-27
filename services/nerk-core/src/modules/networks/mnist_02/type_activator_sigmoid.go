package mnist_02

import (
	"math"
	"nerk-core/src/common/utility/u_color"
)

// https://www.cs.toronto.edu/~lczhang/360/lec/w02/terms.html#Sigmoid-function
// https://developers.google.com/machine-learning/glossary#sigmoid-function
// https://towardsdatascience.com/derivative-of-the-sigmoid-function-536880cf918e

const ActivatorTypeSigmoid ActivatorType = "sigmoid"

func ActivatorRegisterSigmoid() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:  ActivatorTypeSigmoid,
		Color: u_color.ColorBlue,
		Import: func() Activator {
			return &ActivatorSigmoid{}
		},
	})
}

type ActivatorSigmoid struct{}

func (a *ActivatorSigmoid) ActivateLayer(in *Layer) {
	for _, matrix := range in.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = a.ActivateValue(node.Value)
			}
		}
	}
}

func (a *ActivatorSigmoid) ActivateValue(in Value) Value {
	x := in.Float64()
	v := 1 / (1 + math.Exp(-x))
	return Value(v)
}

func (a *ActivatorSigmoid) DeactivateValue(in Value) Value {
	// TODO: reidenzon - Is this correct?!
	//x := a.Activate(in)
	x := in.Float64()
	v := x * (1 - x)
	return Value(v)
}

func (a *ActivatorSigmoid) Type() ActivatorType {
	return ActivatorTypeSigmoid
}
