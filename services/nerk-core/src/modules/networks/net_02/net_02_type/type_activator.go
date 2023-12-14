package net_02_type

type Activator interface {
	ActivateLayer(*Layer)
	ActivateValue(Value) Value
	DeactivateValue(Value) Value
	Type() ActivatorType
}
