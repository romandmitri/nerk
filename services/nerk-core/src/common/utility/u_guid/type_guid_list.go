package u_guid

import (
	"nerk-core/src/common/adapters/u_psql/u_psql_helper"
	"nerk-core/src/common/utility/u_int"
)

type GUIDList []GUID

func (gl *GUIDList) Append(g GUID) {
	*gl = append(*gl, g)
}

func (gl *GUIDList) AppendList(in *GUIDList) {
	if in == nil {
		return
	}
	for _, g := range *in {
		gl.Append(g)
	}
}

func (gl GUIDList) DbToAny() string {
	return u_psql_helper.WhereAnyText(gl.StringList())
}

func (gl *GUIDList) IndexOf(in GUID) *int {
	if gl == nil {
		return nil
	}
	for i, g := range *gl {
		if g == in {
			return &i
		}
	}
	return nil
}

func (gl *GUIDList) IsHas(in GUID) bool {
	if gl == nil {
		return false
	}
	for _, g := range *gl {
		if g == in {
			return true
		}
	}
	return false
}

func (gl *GUIDList) Length() int {
	if gl == nil {
		return 0
	}
	return len(*gl)
}

func (gl GUIDList) Random() *GUID {
	if len(gl) == 0 {
		return nil
	}
	return gl[u_int.RandomMinMax(0, len(gl)-1)].Pointer()
}

func (gl *GUIDList) Remove(g GUID) {
	if gl == nil {
		return
	}
	if i := gl.IndexOf(g); i != nil {
		*gl = append((*gl)[:*i], (*gl)[*i+1:]...)
	}
}

func (gl GUIDList) StringList() []string {
	list := make([]string, 0)
	for _, g := range gl {
		list = append(list, g.String())
	}
	return list
}
