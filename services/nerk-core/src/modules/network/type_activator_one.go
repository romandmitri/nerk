package network

import (
	"nerk-core/src/common/utility/u_color"
)

// ActivatorOne implements Activator interface.
type ActivatorOne struct{}

func (a *ActivatorOne) Activate(in Value) Value {
	return in
}

func (a *ActivatorOne) ActivateNodes(nl NodeList) {
	for _, node := range nl {
		node.ValueNormal = a.Activate(node.ValueRaw)
	}
}

func (a *ActivatorOne) CliString() string {
	return u_color.CliGrey("one")
}

func (a *ActivatorOne) Deactivate(in Value) Value {
	//return in
	return 1
}
