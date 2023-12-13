package net_02_type

import "math"

type ActivatorSoftmax struct{}

func (a *ActivatorSoftmax) ActivateLayer(in *Layer) {
	sum := Value(0)
	for _, matrix := range in.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = a.ActivateValue(node.Value)
				sum += node.Value
			}
		}
	}
	for _, matrix := range in.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value /= sum
			}
		}
	}
}

func (a *ActivatorSoftmax) ActivateValue(in Value) Value {
	return Value(math.Exp(in.Float64()))
}

func (a *ActivatorSoftmax) DeactivateLayer(in *Layer) {
	// TODO: reidenzon - Do something!
}

func (a *ActivatorSoftmax) DeactivateValue(in Value) Value {
	// https://www.mldawn.com/the-derivative-of-softmaxz-function-w-r-t-z/
	// https://eli.thegreenplace.net/2016/the-softmax-function-and-its-derivative/
	// https://towardsdatascience.com/derivative-of-the-softmax-function-and-the-categorical-cross-entropy-loss-ffceefc081d1
	// TODO: reidenzon - Implement this correctly!!!
	return in * (1 - in)
	//return in
}
