package mnist_02

type Activator interface {
	ActivateLayer(*Layer)
	ActivateValue(Value) Value
	DeactivateValue(Value) Value
	Type() ActivatorType
}
