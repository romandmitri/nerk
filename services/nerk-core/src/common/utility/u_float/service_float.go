package u_float

import (
	"math/rand"
	"nerk-core/src/common/utility/u_error"
	"strconv"
)

func Min(a, b float64) float64 {
	if a < b {
		return a
	}
	return b
}

func Max(a, b float64) float64 {
	if a < b {
		return b
	}
	return a
}

type NormalizeInstruction struct {
	InMin   float64
	InMax   float64
	InValue float64
	OutMin  float64
	OutMax  float64
}

func Normalize(in NormalizeInstruction) float64 {
	return in.OutMin + ((in.InValue-in.InMin)/(in.InMax-in.InMin))*(in.OutMax-in.OutMin)
}

func Pointer(i float64) *float64 {
	return &i
}

func RandomMinMax(min float64, max float64) float64 {
	// https://stackoverflow.com/questions/49746992/generate-random-float64-numbers-in-specific-range-using-golang
	return min + rand.Float64()*(max-min)
}

func StringFrom(in string) float64 {
	v, err := strconv.ParseFloat(in, 64)
	u_error.Handle(err)
	return v
}
