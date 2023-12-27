package mnist_02

type WeightGenerator interface {
	New() *Weight
}
