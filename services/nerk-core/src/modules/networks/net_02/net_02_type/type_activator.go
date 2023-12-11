package net_02_type

type Activator interface {
	Activate(Value) Value
	//Deactivate(Value) Value
	//Type() ActivatorType
}
