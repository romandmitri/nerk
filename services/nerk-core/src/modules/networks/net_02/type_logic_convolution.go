package net_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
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
	InActivator Activator
	InFilters   int
	InFilter    FilterInstruction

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
					Guid:      u_guid.NewShort(),
					Label:     LabelNewPixel(x, y),
					Activator: l.InActivator,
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
				nodeBias := &Node{
					Guid:  u_guid.NewShort(),
					Label: "bias",
					Value: 1,
				}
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
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = 0
				for _, edge := range node.Inputs {
					node.Value += edge.Weight.Value * edge.Input.Value
				}
			}
		}
	}
	l.InActivator.ActivateLayer(l.Layer)
}

func (l *LogicConvolution) BackPropagate() {
	learner := l.Layer.Network.Learner

	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Delta = 0
				for _, edge := range node.Outputs {
					node.Delta += edge.Weight.Value * edge.Output.Delta * edge.Output.Activator.DeactivateValue(node.Value)
				}
			}
		}
	}

	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				n := node
				for _, edge := range n.Inputs {
					edge.Weight.Value += -learner.Rate * n.Delta * edge.Input.Value
				}
			}
		}
	}
}

func (l *LogicConvolution) Export() ExportLogic {
	weights := l.Layer.Stack.WeightMap()
	return struct {
		Activator ActivatorType   `json:"activator"`
		Weights   ExportWeightMap `json:"weights"`
		// TODO: reidenzon - Need filter details! ...although only for diagnostics?!
		//Filters `json:"filters"`
		Stack ExportNodeStack `json:"stack"`
	}{
		Activator: l.InActivator.Type(),
		Weights:   weights.Export(),
		Stack:     l.Layer.Stack.Export(),
	}
}

func (l *LogicConvolution) PrintContent() {
	//l.Filters.Print()
	l.Layer.Stack.Print()
}

func (l *LogicConvolution) PrintDetails() string {
	return fmt.Sprintf("filter[%s] filters[%s] weights[%s] activator[%s] edges[%s] output[%s]",
		l.InFilter.Shape().Cli(),
		l.Filters.Shape().Cli(),
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.InActivator.Type().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicConvolution) PumlDetails() string {
	return fmt.Sprintf(`filter: %s
filters: %s
weights: %s,
activator: %s,
edges: %s
output: %s`,
		l.InFilter.Shape().Puml(),
		l.Filters.Shape().Puml(),
		l.Layer.Stack.WeightMap().Shape().Puml(),
		l.InActivator.Type().Puml(),
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicConvolution) Type() LogicType {
	return LogicTypeConvolution
}
