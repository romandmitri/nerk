package net_02

import (
	"nerk-core/src/common/utility/u_int"
)

type WeightMap map[*Weight]bool

func (m WeightMap) Append(in *Weight) {
	if in != nil {
		m[in] = true
	}
}

func (m WeightMap) Export() ExportWeightMap {
	_map := ExportWeightMap{}
	for w, _ := range m {
		_map[w.Guid] = w.Value
	}
	return _map
}

func (m WeightMap) Length() int {
	return len(m)
}

func (m WeightMap) Merge(in WeightMap) {
	for w, _ := range in {
		m.Append(w)
	}
}

func (m WeightMap) Shape() Shape {
	return Shape(u_int.GetHuman(m.Length()))
}
