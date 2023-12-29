package u_bool

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_int"
	"strconv"
)

func Color(in *bool) (u_color.Color, string) {
	if in == nil {
		return u_color.ColorGrey, "nil"
	}
	if *in == true {
		return u_color.ColorGreen, "true"
	}
	return u_color.ColorRed, "false"
}

func CliString(in *bool) string {
	c, s := Color(in)
	return u_color.CliColor(c, s)
}

func ParsePointer(in *bool, def bool) bool {
	if in == nil {
		return def
	}
	return *in
}

func ParseString(in string) bool {
	value, _ := strconv.ParseBool(in)
	return value
}

func Pointer(in bool) *bool {
	return &in
}

func PumlString(in *bool) string {
	c, s := Color(in)
	return u_color.PumlColor(c, s)
}

func String(in *bool) string {
	_, s := Color(in)
	return s
}

func Random() bool {
	return u_int.RandomMinMax(0, 1) == 0
}
