package network

import (
	"math"
	"nerk-core/src/common/utility/u_color"
)

// https://www.cs.toronto.edu/~lczhang/360/lec/w02/terms.html#Sigmoid-function
// https://developers.google.com/machine-learning/glossary#sigmoid-function

// ActivatorSigmoid implements Activator interface.
type ActivatorSigmoid struct{}

func (a *ActivatorSigmoid) Activate(in Value) Value {
	x := in.Float64()
	y := 1 / (1 + math.Exp(-x))
	return Value(y)
}

func (a *ActivatorSigmoid) ActivateNodes(nl NodeList) {
	for _, node := range nl {
		node.ValueNormal = a.Activate(node.ValueRaw)
	}
}

func (a *ActivatorSigmoid) CliString() string {
	return u_color.CliCyan("sigmoid")
}

func (a *ActivatorSigmoid) Deactivate(in Value) Value {
	// https://towardsdatascience.com/derivative-of-the-sigmoid-function-536880cf918e
	// TODO: reidenzon - Is this correct?!
	//x := a.Activate(in)
	x := in.Float64()
	v := x * (1 - x)
	return Value(v)
}
