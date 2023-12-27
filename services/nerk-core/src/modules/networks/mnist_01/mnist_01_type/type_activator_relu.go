package mnist_01_type

import (
	"nerk-core/src/common/utility/u_color"
)

// https://www.cs.toronto.edu/~lczhang/360/lec/w02/terms.html#Rectifier-function
// https://developers.google.com/machine-learning/glossary#ReLU

const ActivatorTypeRelu ActivatorType = "relu"

// Deprecated: TODO: reidenzon - This does NOT work as expected!
type ActivatorRelu struct{}

func init() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:      ActivatorTypeRelu,
		Color:     u_color.ColorCyan,
		Activator: &ActivatorRelu{},
	})
}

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

func (a *ActivatorRelu) Type() ActivatorType {
	return ActivatorTypeRelu
}

func (a *ActivatorRelu) Deactivate(in Value) Value {
	// https://stats.stackexchange.com/questions/333394/what-is-the-derivative-of-the-relu-activation-function
	if in <= 0 {
		return 0
	}
	return 1
}
