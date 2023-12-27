package mnist_02

type Losser interface {
	ComputeLoss(*Network) Loss
}
