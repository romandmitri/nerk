package u_bool

import (
	"nerk-core/src/common/utility/u_int"
	"strconv"
)

func ParsePointer(in *bool, def bool) bool {
	if in == nil {
		return def
	}
	return *in
}

func Pointer(in bool) *bool {
	return &in
}

func StringFrom(in string) bool {
	value, _ := strconv.ParseBool(in)
	return value
}

func Random() bool {
	return u_int.RandomMinMax(0, 1) == 0
}
