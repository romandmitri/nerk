package net_02_type

import "fmt"

type Value float64

func (v Value) Float64() float64 {
	return float64(v)
}

func (v Value) String() string {
	return fmt.Sprintf("%.2f", v)
}
