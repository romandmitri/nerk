package class_v2

type WeightGeneratorNil struct{}

func (g *WeightGeneratorNil) New() *Weight {
	return nil
}
