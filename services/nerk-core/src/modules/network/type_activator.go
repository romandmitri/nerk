package network

// TODO: reidenzon - Register with ActivatorTypeInfo map, etc...?!

type Activator interface {
	Activate(Value) Value
	Deactivate(Value) Value
	CliString() string
}
