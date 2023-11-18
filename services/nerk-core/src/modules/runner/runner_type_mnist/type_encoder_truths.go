package runner_type_mnist

import (
	"nerk-core/src/modules/network/network_type"
)

type EncoderTruths struct{}

func (e *EncoderTruths) Encode(labelList network_type.LabelList, in network_type.Label) network_type.ValueList {
	valueList := make(network_type.ValueList, 0, len(labelList))
	for _, label := range labelList {
		v := float64(0)
		if label == in {
			v = 1
		}
		value := network_type.ValueNew(v)
		valueList.Append(value)
	}
	return valueList
}
