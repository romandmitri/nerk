package class_v2

type Losser interface {
	ComputeLoss(*Network) Loss
}
