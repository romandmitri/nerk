package net_02_type

type ActivatorEmpty struct{}

func (a *ActivatorEmpty) Activate(in Value) Value {
	return in
}
