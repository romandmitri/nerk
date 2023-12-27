package mnist_01_type

// TODO: reidenzon - Register with ActivatorTypeInfo map, etc...?!

type Activator interface {
	Activate(Value) Value
	ActivateNodes(NodeList)

	Deactivate(Value) Value

	Type() ActivatorType
}
