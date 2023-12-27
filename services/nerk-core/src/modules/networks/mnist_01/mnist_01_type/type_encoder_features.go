package mnist_01_type

import (
	"nerk-core/src/common/utility/u_float"
)

type EncoderFeatures struct {
}

func (e *EncoderFeatures) Encode(inList []string) ValueList {
	valueList := make(ValueList, 0, len(inList))
	for _, field := range inList {
		value := ValueNew(u_float.StringFrom(field) / 255)
		valueList.Append(value)
	}
	return valueList
}
