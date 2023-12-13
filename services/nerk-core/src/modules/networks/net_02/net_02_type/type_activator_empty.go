package net_02_type

type ActivatorEmpty struct{}

func (a *ActivatorEmpty) ActivateLayer(in *Layer) {

}

func (a *ActivatorEmpty) ActivateValue(in Value) Value {
	return in
}

func (a *ActivatorEmpty) DeactivateLayer(in *Layer) {

}

func (a *ActivatorEmpty) DeactivateValue(in Value) Value {
	return 1
}
