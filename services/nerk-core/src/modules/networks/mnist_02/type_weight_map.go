package mnist_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_int"
)

type WeightMap map[u_guid.GUID]*Weight

func (m WeightMap) Append(in *Weight) {
	if in == nil {
		return
	}
	m[in.Guid] = in
}

func (m WeightMap) Export() ExportWeightMap {
	_map := ExportWeightMap{}
	for _, w := range m {
		_map[w.Guid] = w.Value
	}
	return _map
}

func (m WeightMap) Get(in u_guid.GUID) *Weight {
	w, ok := m[in]
	if ok {
		return w
	}
	u_error.Throw(fmt.Sprintf("Weight [%s] does NOT exist!", in))
	return nil
}

func (m WeightMap) IsHas(in u_guid.GUID) bool {
	_, ok := m[in]
	return ok
}

func (m WeightMap) Length() int {
	return len(m)
}

func (m WeightMap) Merge(in WeightMap) {
	for _, w := range in {
		m.Append(w)
	}
}

func (m WeightMap) Shape() Shape {
	return Shape(u_int.GetHuman(m.Length()))
}
