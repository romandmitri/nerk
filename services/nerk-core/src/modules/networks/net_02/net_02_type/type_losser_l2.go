package net_02_type

import "math"

type LosserL2 struct{}

func (l *LosserL2) ComputeLoss(n *Network) Loss {
	loss := float64(0)
	for _, matrix := range n.LayerTruth.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				for _, edge := range node.Inputs {
					v1 := edge.Input.Value.Float64()
					v2 := edge.Output.Value.Float64()
					loss += math.Pow(v2-v1, 2)
				}
			}
		}
	}
	return Loss(loss)
}
