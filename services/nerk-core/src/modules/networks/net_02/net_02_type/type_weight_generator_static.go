package net_02_type

type WeightGeneratorStatic struct {
	Weight Weight
}

func (g *WeightGeneratorStatic) New() *Weight {
	return g.Weight.Pointer()
}
