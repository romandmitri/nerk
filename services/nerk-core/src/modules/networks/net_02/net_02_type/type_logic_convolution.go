package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeConvolution LogicType = "convolution"

func LogicRegisterConvolution() {
	LogicRegister(LogicTypeInfo{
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
	weightGenerator := &WeightGeneratorRange{Min: -.5, Max: +.5}

	// Master stack contains NodeMatrix for every input layer.
	inStack := NodeStack{}
	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			inStack.Append(inMatrix)
		}
	}

	// Generate filters.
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

	// Generate output matrix stack to match filter count.
	for l.Layer.Stack.Depth() < l.InFilters {
		m := NodeMatrix{}
		for x := 0; x < xMax; x++ {
			mX := NodeVector{}
			for y := 0; y < yMax; y++ {
				node := &Node{
					Label: LabelNewPixel(x, y),
				}
				mX.Append(node)
			}
			m.Append(mX)
		}
		l.Layer.Stack.Append(m)
	}

	// Connect nodes in output matrix stack to patches of input matrix stack.
	for d := 0; d < l.Layer.Stack.Depth(); d++ {
		filter := l.Filters[d]
		matrix := l.Layer.Stack[d]
		for x := 0; x < xMax; x++ {
			for y := 0; y < yMax; y++ {
				node := matrix[x][y]
				nodeBias := &Node{Label: "bias", Value: 1}
				node.ConnectInput(nodeBias, filter.Bias)
				for m, inMatrix := range inStack {
					nodePatch := inMatrix.NodePatch(x*fIn.Stride, y*fIn.Stride, fIn.Width, fIn.Height)
					node.ConnectPatch(nodePatch, filter.Weights[m])
				}
			}
		}
	}
}

func (l *LogicConvolution) ApplyInstance(in *Instance) {
	//activator := &ActivatorRelu{}
	// TODO: reidenzon - Finish me!
	//for _, matrix := range l.Layer.Stack {
	//	for _, vector := range matrix {
	//		for _, node := range vector {
	//			// TODO: reidenzon - Change this up?!
	//			//  The following activates on the final value instead
	//			//  of activating result from each matrix individually.
	//			node.Value = 0
	//			for _, edge := range node.Inputs {
	//				node.Value += Value(*edge.Weight) * edge.Input.Value
	//			}
	//			node.Value = node.Activator.Activate(node.Value)
	//		}
	//	}
	//}
}

func (l *LogicConvolution) BackPropagate() {
	//l.Layer.Stack.ComputeDeltas()
	//l.Layer.Stack.ComputeWeights()
}

func (l *LogicConvolution) PrintContent() {
	l.Filters.Print()
	l.Layer.Stack.Print()
}

func (l *LogicConvolution) PrintDetails() string {
	return fmt.Sprintf("filters[%s] weights[%s] edges[%s] output[%s]",
		l.Filters.Shape().Cli(),
		l.Layer.Stack.WeightCounter().Shape().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicConvolution) PumlDetails() string {
	return fmt.Sprintf(`filters: %s
weights: %s,
edges: %s
output: %s`,
		l.Filters.Shape().Puml(),
		l.Layer.Stack.WeightCounter().Shape().Puml(),
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicConvolution) Type() LogicType {
	return LogicTypeConvolution
}
