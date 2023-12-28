package class_v2

import (
	"nerk-core/src/common/utility/u_float"
	"nerk-core/src/common/utility/u_guid"
)

type WeightGeneratorRange struct {
	Network *Network

	Min float64
	Max float64
}

func (g *WeightGeneratorRange) New() *Weight {
	w := &Weight{
		Guid:  u_guid.NewShort(),
		Value: Value(u_float.RandomMinMax(g.Min, g.Max)),
	}
	g.Network.Weights.Append(w)
	return w
}
