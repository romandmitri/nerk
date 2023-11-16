package u_bool

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_int"
	"strconv"
)

func CliColor(in *bool) (u_color.Color, string) {
	if in == nil {
		return u_color.ColorGrey, "nil"
	}
	if *in == true {
		return u_color.ColorGreen, "true"
	}
	return u_color.ColorRed, "false"
}

func CliString(in *bool) string {
	c, s := CliColor(in)
	return u_color.CliColor(c, s)
}

func ParsePointer(in *bool, def bool) bool {
	if in == nil {
		return def
	}
	return *in
}

func Pointer(in bool) *bool {
	return &in
}

func String(in *bool) string {
	_, s := CliColor(in)
	return s
}

func StringFrom(in string) bool {
	value, _ := strconv.ParseBool(in)
	return value
}

func Random() bool {
	return u_int.RandomMinMax(0, 1) == 0
}
