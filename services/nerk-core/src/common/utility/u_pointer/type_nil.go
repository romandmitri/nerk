package u_pointer

import "nerk-core/src/common/utility/u_bool"

type Nil interface {
	IsNil() bool
}

func IsAllNil(nl ...Nil) bool {
	for _, n := range nl {
		if !n.IsNil() {
			return false
		}
	}
	return true
}

func IsAllNotNil(nl ...Nil) bool {
	for _, n := range nl {
		if n.IsNil() { // n == nil
			return false
		}
	}
	return true
}

func IsAllSame(nl ...Nil) *bool {
	if IsAllNil(nl...) {
		return u_bool.Pointer(true)
	}
	if !IsAllNotNil(nl...) {
		return u_bool.Pointer(false)
	}
	return nil
}
