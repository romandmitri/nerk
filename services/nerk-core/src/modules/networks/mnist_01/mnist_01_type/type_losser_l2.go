package mnist_01_type

import (
	"math"
	"nerk-core/src/common/utility/u_error"
)

// https://developers.google.com/machine-learning/glossary#l2-loss

// LosserL2 implements Losser interface.
type LosserL2 struct{}

func (l *LosserL2) ComputeLoss(layerOutput, layerTruth *Layer) Loss {
	outputValues := layerOutput.Values()
	truthValues := layerTruth.Values()
	length := len(outputValues)
	if length != len(truthValues) {
		u_error.Throw("outputValues != truthValues")
	}
	loss := float64(0)
	for i, _ := range truthValues {
		y1 := truthValues[i].Float64()
		y2 := outputValues[i].Float64()
		loss += math.Pow(y1-y2, 2)
	}
	loss /= float64(length)
	return Loss(loss)
}
