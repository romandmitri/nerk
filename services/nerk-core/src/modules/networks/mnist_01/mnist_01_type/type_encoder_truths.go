package mnist_01_type

type EncoderTruths struct{}

func (e *EncoderTruths) Encode(labelList LabelList, in Label) ValueList {
	valueList := make(ValueList, 0, len(labelList))
	for _, label := range labelList {
		v := float64(0)
		if label == in {
			v = 1
		}
		value := ValueNew(v)
		valueList.Append(value)
	}
	return valueList
}
