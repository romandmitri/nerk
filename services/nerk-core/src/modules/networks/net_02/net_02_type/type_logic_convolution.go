package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeConvolution LogicType = "convolution"

func LogicConvolutionRegister() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeConvolution,
		Color: u_color.ColorBlue,
	})
}

type LogicConvolution struct {

	// Instruction.
	InFilters int
	InFilter  FilterInstruction

	// Runtime.
	Layer   *Layer
	Filters FilterList
}

func (l *LogicConvolution) Init(in *Layer) {
	l.Layer = in
	fIn := l.InFilter
	activator := &ActivatorRelu{}
	weightGenerator := &WeightGeneratorRange{Min: -1, Max: +1}

	// TODO: reidenzon - Reset for DEBUG only!
	//l.Filters = FilterList{}

	// Master stack contains NodeMatrix for every input layer.
	inStack := NodeMatrixStack{}
	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			inStack.Append(inMatrix)
		}
	}

	for l.Filters.Length() < l.InFilters {
		filter := &Filter{
			Bias: weightGenerator.New(),
		}
		for filter.Depth() < inStack.Depth() {
			wMatrix := WeightMatrixNew(fIn.Width, fIn.Height, weightGenerator)
			filter.Weights.Append(wMatrix)
		}
		l.Filters.Append(filter)
	}

	xMax := fIn.Xmax(inStack.Width())
	yMax := fIn.Ymax(inStack.Height())

	for l.Layer.Stack.Depth() < l.InFilters {
		m := NodeMatrix{}
		for x := 0; x < xMax; x++ {
			mX := NodeVector{}
			for y := 0; y < yMax; y++ {
				node := &Node{
					Layer:     l.Layer,
					Label:     Label(fmt.Sprintf("%d,%d", x, y)),
					Activator: activator,
				}
				mX.Append(node)
			}
			m.Append(mX)
		}
		l.Layer.Stack.Append(m)
	}

	for d := 0; d < l.Layer.Stack.Depth(); d++ {
		filter := l.Filters[d]
		matrix := l.Layer.Stack[d]
		for x := 0; x < xMax; x++ {
			for y := 0; y < yMax; y++ {
				node := matrix[x][y]
				for m, inMatrix := range inStack {
					nodePatch := inMatrix.NodePatch(x*fIn.Stride, y*fIn.Stride, fIn.Width, fIn.Height)
					node.ConnectPatch(nodePatch, filter.Weights[m])
				}
			}
		}
	}
}

func (l *LogicConvolution) ApplyInstance(in *Instance) {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				// TODO: reidenzon
				//  The following logic activates on the final value instead
				//  of activating result from each matrix individually.
				node.Value = 0
				for _, edge := range node.Inputs {
					node.Value += Value(*edge.Weight) * edge.Input.Value
				}
				// TODO: reidenzon - Add the bias... and/or create Edge for bias!
				node.Value = node.Activator.Activate(node.Value)
			}
		}
	}
}

func (l *LogicConvolution) PrintContent() {
	l.Filters.Print()
	l.Layer.Stack.Print()
}

func (l *LogicConvolution) PrintDetails() string {
	return fmt.Sprintf("filters[%s] output[%s]",
		Shape(fmt.Sprintf("%d", l.Filters.Length())).Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicConvolution) PumlDetails() string {
	return fmt.Sprintf("filter: %s\noutput: %s",
		l.InFilter.Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicConvolution) Type() LogicType {
	return LogicTypeConvolution
}
