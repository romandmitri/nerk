package u_string

import (
	"fmt"
	"nerk-core/src/common/utility/u_int"
)

type StringList []String

func (sl StringList) IsPrefixOfAny(in ...fmt.Stringer) bool {
	for _, s := range sl {
		if s.IsPrefixOfAny(in...) {
			return true
		}
	}
	return false
}

func (sl StringList) Random() *String {
	if len(sl) == 0 {
		return nil
	}
	return sl[u_int.RandomMinMax(0, len(sl)-1)].Pointer()
}
