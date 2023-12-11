package net_02_type

import "nerk-core/src/common/utility/u_float"

type WeightGeneratorRange struct {
	Min float64
	Max float64
}

func (g *WeightGeneratorRange) New() *Weight {
	return Weight(u_float.RandomMinMax(g.Min, g.Max)).Pointer()
}
