package net_02

import (
	"nerk-core/src/common/utility/u_float"
	"nerk-core/src/common/utility/u_guid"
)

type WeightGeneratorRange struct {
	Min float64
	Max float64
}

func (g *WeightGeneratorRange) New() *Weight {
	return &Weight{
		Guid:  u_guid.NewShort(),
		Value: Value(u_float.RandomMinMax(g.Min, g.Max)),
	}
}
