package net_02_type

import "nerk-core/src/common/utility/u_int"

type EdgeCounter map[*Edge]bool

func (ec EdgeCounter) Append(in *Edge) {
	ec[in] = true
}

func (ec EdgeCounter) Length() int {
	return len(ec)
}

func (ec EdgeCounter) Merge(in EdgeCounter) {
	for e, _ := range in {
		ec.Append(e)
	}
}

func (ec EdgeCounter) Shape() Shape {
	return Shape(u_int.GetHuman(ec.Length()))
}
