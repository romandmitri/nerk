package class_v2

import (
	"fmt"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_int"
)

type NodeMap map[u_guid.GUID]*Node

func (m NodeMap) Append(in *Node) {
	if in == nil {
		return
	}
	if m.IsHas(in.Guid) {
		u_error.Throw(fmt.Sprintf("Node [%s] already exists!", in.Guid))
	}
	m[in.Guid] = in
}

func (m NodeMap) Get(in u_guid.GUID) *Node {
	if n, ok := m[in]; ok {
		return n
	}
	u_error.Throw(fmt.Sprintf("Node [%s] does NOT exist!", in))
	return nil
}

func (m NodeMap) GetGenerateBias(in u_guid.GUID) *Node {
	if n, ok := m[in]; ok {
		return n
	}
	n := NodeBias()
	n.Guid = in
	m.Append(n)
	return n
}

func (m NodeMap) IsHas(in u_guid.GUID) bool {
	_, ok := m[in]
	return ok
}

func (m NodeMap) Length() int {
	return len(m)
}

func (m NodeMap) Merge(in NodeMap) {
	for _, n := range in {
		m.Append(n)
	}
}

func (m NodeMap) Shape() Shape {
	return Shape(u_int.GetHuman(m.Length()))
}
