package exp01

import (
	"nerk-core/src/modules/network"
)

type EncoderTruths struct{}

func (e *EncoderTruths) Encode(labelList network.LabelList, in network.Label) network.ValueList {
	valueList := make(network.ValueList, 0, len(labelList))
	for _, label := range labelList {
		v := float64(0)
		if label == in {
			v = 1
		}
		value := network.ValueNew(v)
		valueList.Append(value)
	}
	return valueList
}
