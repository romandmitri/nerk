package network

import (
	"nerk-core/src/common/utility/u_color"
)

// https://www.cs.toronto.edu/~lczhang/360/lec/w02/terms.html#Rectifier-function
// https://developers.google.com/machine-learning/glossary#ReLU

// Deprecated: TODO: reidenzon - This does NOT work as expected!
// ActivatorRelu implements Activator interface.
type ActivatorRelu struct{}

func (a *ActivatorRelu) Activate(in Value) Value {
	if in <= 0 {
		return 0
	}
	return in
}

func (a *ActivatorRelu) ActivateNodes(nl NodeList) {
	for _, node := range nl {
		node.ValueNormal = a.Activate(node.ValueRaw)
	}
}

func (a *ActivatorRelu) CliString() string {
	return u_color.CliCyan("relu")
}

func (a *ActivatorRelu) Deactivate(in Value) Value {
	// https://stats.stackexchange.com/questions/333394/what-is-the-derivative-of-the-relu-activation-function
	if in <= 0 {
		return 0
	}
	return 1
}
