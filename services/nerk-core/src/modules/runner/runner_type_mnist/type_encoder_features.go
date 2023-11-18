package runner_type_mnist

import (
	"nerk-core/src/common/utility/u_float"
	"nerk-core/src/modules/network/network_type"
)

type EncoderFeatures struct {
}

func (e *EncoderFeatures) Encode(inList []string) network_type.ValueList {
	valueList := make(network_type.ValueList, 0, len(inList))
	for _, field := range inList {
		value := network_type.ValueNew(u_float.StringFrom(field) / 255)
		valueList.Append(value)
	}
	return valueList
}
