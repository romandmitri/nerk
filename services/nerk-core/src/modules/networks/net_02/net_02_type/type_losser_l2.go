package net_02_type

import "math"

type LosserL2 struct{}

func (l *LosserL2) ComputeLoss(n *Network) Loss {
	loss := float64(0)
	vector := n.LayerTruth.Stack[0][0]
	for _, node := range vector {
		loss += math.Pow(node.Delta.Float64(), 2)
	}
	return Loss(loss)
}
