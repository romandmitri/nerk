package mnist_02

import (
	"fmt"
)

type FilterInstruction struct {
	Width  int
	Height int
	Stride int
}

func FilterInstructionNew(d int) FilterInstruction {
	return FilterInstruction{Width: d, Height: d, Stride: d}
}

func (f FilterInstruction) Export() ExportFilterInstruction {
	return ExportFilterInstruction{
		Width:  f.Width,
		Height: f.Height,
		Stride: f.Stride,
	}
}

func (f FilterInstruction) Shape() Shape {
	return Shape(fmt.Sprintf("%dx%d +%d(s)", f.Width, f.Height, f.Stride))
}

func (f FilterInstruction) Xmax(inWidth int) int {
	// TODO: reidenzon - Try floor(1+(W-f.W)/stride) instead?!
	// https://towardsdatascience.com/forward-and-backward-propagation-of-pooling-layers-in-convolutional-neural-networks-11e36d169bec
	//return 1 + (inWidth-f.Width)/f.Stride
	return (inWidth - f.Width + f.Stride) / f.Stride
}

func (f FilterInstruction) Ymax(inHeight int) int {
	//return 1 + (inHeight-f.Width)/f.Stride
	return (inHeight - f.Height + f.Stride) / f.Stride
}
