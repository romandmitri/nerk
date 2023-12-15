package net_02

import "nerk-core/src/common/utility/u_guid"

type WeightGeneratorStatic struct {
	Value Value
}

func (g *WeightGeneratorStatic) New() *Weight {
	return &Weight{
		Guid:  u_guid.NewShort(),
		Value: g.Value,
	}
}
