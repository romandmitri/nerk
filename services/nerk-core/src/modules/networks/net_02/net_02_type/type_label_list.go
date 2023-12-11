package net_02_type

import "fmt"

type LabelList []Label

func LabelListNew(min, max int) LabelList {
	list := LabelList{}
	for i := min; i <= max; i++ {
		list.Append(Label(fmt.Sprintf("%d", i)))
	}
	return list
}

func (ll *LabelList) Append(in Label) {
	*ll = append(*ll, in)
}

func (ll LabelList) Length() int {
	return len(ll)
}
