package net_02_type

import (
	"nerk-core/src/common/utility/u_int"
)

type WeightCounter map[*Weight]bool

func (wc WeightCounter) Append(in *Weight) {
	if in != nil {
		wc[in] = true
	}
}

func (wc WeightCounter) Length() int {
	return len(wc)
}

func (wc WeightCounter) Merge(in WeightCounter) {
	for w, _ := range in {
		wc.Append(w)
	}
}

func (wc WeightCounter) Shape() Shape {
	return Shape(u_int.GetHuman(wc.Length()))
}
