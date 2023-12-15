package net_02

type WeightGeneratorNil struct{}

func (g *WeightGeneratorNil) New() *Weight {
	return nil
}
