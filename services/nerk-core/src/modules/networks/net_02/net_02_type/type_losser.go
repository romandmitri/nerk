package net_02_type

type Losser interface {
	ComputeLoss(*Network) Loss
}
