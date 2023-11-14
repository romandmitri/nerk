package u_int

import (
	"math/rand"
	"strconv"

	"nerk-core/src/common/utility/u_error"
)

func Min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func Max(a, b int) int {
	if a < b {
		return b
	}
	return a
}

type NormalizeInstruction struct {
	InMin   int
	InMax   int
	InValue int
	OutMin  int
	OutMax  int
}

func Normalize(in NormalizeInstruction) int {
	return in.OutMin + int((float64(in.InValue-in.InMin)/float64(in.InMax-in.InMin))*float64(in.OutMax-in.OutMin))
}

func Pointer(i int) *int {
	return &i
}

func RandomMinMax(min int, max int) int {
	if min >= max {
		return max
	}
	return rand.Intn(max-min+1) + min
}

func StringFrom(in string) int {
	v, err := strconv.Atoi(in)
	u_error.Handle(err)
	return v
}
