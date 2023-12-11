package net_02_type

import "fmt"

type FilterInstruction struct {
	Width  int
	Height int
	Stride int
}

func (f FilterInstruction) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d +%d(s)", f.Width, f.Height, f.Stride))
}

func (f FilterInstruction) Xmax(w int) int {
	return (w - f.Width + f.Stride) / f.Stride
}

func (f FilterInstruction) Ymax(h int) int {
	return (h - f.Height + f.Stride) / f.Stride
}
