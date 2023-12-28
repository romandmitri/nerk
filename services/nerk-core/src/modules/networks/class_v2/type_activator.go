package class_v2

type Activator interface {
	ActivateLayer(*Layer)
	ActivateValue(Value) Value
	DeactivateValue(Value) Value
	Type() ActivatorType
}
