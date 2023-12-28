package class_v2

import "nerk-core/src/common/utility/u_color"

const ActivatorTypeEmpty ActivatorType = "empty"

func ActivatorRegisterEmpty() {
	ActivatorRegister(ActivatorTypeInfo{
		Type:  ActivatorTypeEmpty,
		Color: u_color.ColorGrey,
		Import: func() Activator {
			return &ActivatorEmpty{}
		},
	})
}

type ActivatorEmpty struct{}

func (a *ActivatorEmpty) ActivateLayer(in *Layer) {

}

func (a *ActivatorEmpty) ActivateValue(in Value) Value {
	return in
}

func (a *ActivatorEmpty) DeactivateValue(in Value) Value {
	return 1
}

func (a *ActivatorEmpty) Type() ActivatorType {
	return ActivatorTypeEmpty
}
