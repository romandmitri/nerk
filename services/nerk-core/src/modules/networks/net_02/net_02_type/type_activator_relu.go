package net_02_type

import "math"

type ActivatorRelu struct{}

func (a *ActivatorRelu) Activate(in Value) Value {
	return Value(math.Max(0, in.Float64()))
}

func (a *ActivatorRelu) Deactivate(in Value) Value {
	// https://stats.stackexchange.com/questions/333394/what-is-the-derivative-of-the-relu-activation-function
	if in <= 0 {
		return 0
	}
	return 1
}
