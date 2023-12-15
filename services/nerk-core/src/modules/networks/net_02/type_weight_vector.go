package net_02

type WeightVector []*Weight

func (v *WeightVector) Append(in *Weight) {
	*v = append(*v, in)
}
