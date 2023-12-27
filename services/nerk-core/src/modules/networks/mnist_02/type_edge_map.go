package mnist_02

import "nerk-core/src/common/utility/u_int"

type EdgeMap map[*Edge]bool

func (ec EdgeMap) Append(in *Edge) {
	ec[in] = true
}

func (ec EdgeMap) Length() int {
	return len(ec)
}

func (ec EdgeMap) Merge(in EdgeMap) {
	for e, _ := range in {
		ec.Append(e)
	}
}

func (ec EdgeMap) Shape() Shape {
	return Shape(u_int.GetHuman(ec.Length()))
}
