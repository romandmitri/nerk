package network_activator

import "nerk-core/src/modules/network/network_type"

// TODO: reidenzon - Register with ActivatorTypeInfo map, etc...?!

type Activator interface {
	Activate(network_type.Value) network_type.Value
	CliString() string
}
