package class_v2

import "math"

type LosserL2 struct{}

func (l *LosserL2) ComputeLoss(n *Network) Loss {
	loss := float64(0)
	for _, matrix := range n.LayerTruth.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				loss += math.Pow(node.Delta.Float64(), 2)
			}
		}
	}
	return Loss(loss)
}
