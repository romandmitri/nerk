package network_activator_sigmoid

import (
	"math"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/modules/network/network_type"
)

// https://www.cs.toronto.edu/~lczhang/360/lec/w02/terms.html#Sigmoid-function
// https://developers.google.com/machine-learning/glossary#sigmoid-function

type Activator struct{}

func (a *Activator) Activate(in network_type.Value) network_type.Value {
	x := in.Float64()
	y := 1 / (1 + math.Exp(-x))
	return network_type.Value(y)
}

func (a *Activator) CliString() string {
	return u_color.CliGreen("sigmoid")
}
