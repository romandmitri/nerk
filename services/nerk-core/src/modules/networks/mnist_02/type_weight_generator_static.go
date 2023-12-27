package mnist_02

import "nerk-core/src/common/utility/u_guid"

type WeightGeneratorStatic struct {
	Network *Network

	Value Value
}

func (g *WeightGeneratorStatic) New() *Weight {
	w := &Weight{
		Guid:  u_guid.NewShort(),
		Value: g.Value,
	}
	g.Network.Weights.Append(w)
	return w
}
