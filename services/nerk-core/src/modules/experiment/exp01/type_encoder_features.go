package exp01

import (
	"nerk-core/src/common/utility/u_float"
	"nerk-core/src/modules/network"
)

type EncoderFeatures struct {
}

func (e *EncoderFeatures) Encode(inList []string) network.ValueList {
	valueList := make(network.ValueList, 0, len(inList))
	for _, field := range inList {
		value := network.ValueNew(u_float.StringFrom(field) / 255)
		valueList.Append(value)
	}
	return valueList
}
