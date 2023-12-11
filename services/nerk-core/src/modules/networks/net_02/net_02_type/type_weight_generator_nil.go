package net_02_type

type WeightGeneratorNil struct{}

func (g *WeightGeneratorNil) New() *Weight {
	return nil
}
