package net_02

type Losser interface {
	ComputeLoss(*Network) Loss
}
