package class_v1_type

import "fmt"

type LabelList []Label

func LabelListNew(length int) LabelList {
	labelList := make(LabelList, 0, length)
	for i := 0; i < length; i++ {
		labelList.Append(Label(fmt.Sprintf("%d", i)))
	}
	return labelList
}

func (ll *LabelList) Append(in Label) {
	*ll = append(*ll, in)
}
