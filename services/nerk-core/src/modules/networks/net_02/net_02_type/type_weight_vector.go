package net_02_type

type WeightVector []*Weight

func (v *WeightVector) Append(in *Weight) {
	*v = append(*v, in)
}

func WeightVectorFromFloats(inList ...float64) WeightVector {
	v := WeightVector{}
	for _, in := range inList {
		v.Append(Weight(in).Pointer())
	}
	return v
}
