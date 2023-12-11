package net_02_type

import "math"

type ActivatorRelu struct{}

func (a *ActivatorRelu) Activate(in Value) Value {
	return Value(math.Max(0, in.Float64()))
}
