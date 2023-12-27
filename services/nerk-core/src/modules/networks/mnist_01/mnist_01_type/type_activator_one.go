package mnist_01_type

import (
	"nerk-core/src/common/utility/u_color"
)

const ActivatorTypeOne ActivatorType = "one"

type ActivatorOne struct{}

func init() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:      ActivatorTypeOne,
		Color:     u_color.ColorGrey,
		Activator: &ActivatorOne{},
	})
}

func (a *ActivatorOne) Activate(in Value) Value {
	return in
}

func (a *ActivatorOne) ActivateNodes(nl NodeList) {
	for _, node := range nl {
		node.ValueNormal = a.Activate(node.ValueRaw)
	}
}

func (a *ActivatorOne) Type() ActivatorType {
	return ActivatorTypeOne
}

func (a *ActivatorOne) Deactivate(in Value) Value {
	//return in
	return 1
}
