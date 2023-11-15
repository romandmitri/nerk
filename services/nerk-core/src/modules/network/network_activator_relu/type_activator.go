package network_activator_relu

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/modules/network/network_type"
)

// https://www.cs.toronto.edu/~lczhang/360/lec/w02/terms.html#Rectifier-function
// https://developers.google.com/machine-learning/glossary#ReLU

type Activator struct{}

func (a *Activator) Activate(in network_type.Value) network_type.Value {
	if in <= 0 {
		return 0
	}
	return in
}

func (a *Activator) CliString() string {
	return u_color.CliYellow("relu")
}
