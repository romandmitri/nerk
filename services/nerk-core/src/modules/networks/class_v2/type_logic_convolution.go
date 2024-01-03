package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
)

const LogicTypeConvolution LogicType = "convolution"

func LogicRegisterConvolution() {
	LogicRegister(LogicTypeInfo{
		Type:   LogicTypeConvolution,
		Color:  u_color.ColorBlue,
		Import: LogicConvolutionImport,
	})
}

type LogicConvolutionInstruction struct {
	Activator Activator
	Filters   int
	Filter    FilterInstruction
}

func (in LogicConvolutionInstruction) Export() ExportLogicConvolutionInstruction {
	return ExportLogicConvolutionInstruction{
		Activator: in.Activator.Type(),
		Filters:   in.Filters,
		Filter:    in.Filter.Export(),
	}
}

type LogicConvolution struct {
	In      LogicConvolutionInstruction
	Layer   *Layer
	Filters FilterList
}

func (l *LogicConvolution) Init(in *Layer) {
	l.Layer = in
	fIn := l.In.Filter
	wgBias := &WeightGeneratorRange{Network: in.Network, Min: 0, Max: +.5}
	wgNode := &WeightGeneratorRange{Network: in.Network, Min: -.5, Max: +.5}

	// Master stack contains NodeMatrix for every input layer.
	inStack := NodeStack{}
	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			inStack.Append(inMatrix)
		}
	}

	// Generate filters.
	for l.Filters.Length() < l.In.Filters {
		filter := &Filter{
			Bias: wgBias.New(),
		}
		for filter.Depth() < inStack.Depth() {
			wMatrix := WeightMatrixNew(fIn.Width, fIn.Height, wgNode)
			filter.Weights.Append(wMatrix)
		}
		l.Filters.Append(filter)
	}

	xMax := fIn.Xmax(inStack.Width())
	yMax := fIn.Ymax(inStack.Height())

	// Generate output matrix stack to match filter count.
	for l.Layer.Stack.Depth() < l.In.Filters {
		m := NodeMatrix{}
		for x := 0; x < xMax; x++ {
			mX := NodeVector{}
			for y := 0; y < yMax; y++ {
				node := &Node{
					Guid:      u_guid.NewShort(),
					Label:     LabelNewPixel(x, y),
					Activator: l.In.Activator,
				}
				in.Network.Nodes.Append(node)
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
				nodeBias := NodeBias()
				in.Network.Nodes.Append(nodeBias)
				node.ConnectInput(nodeBias, filter.Bias)
				for m, inMatrix := range inStack {
					nodePatch := inMatrix.NodePatch(x*fIn.Stride, y*fIn.Stride, fIn.Width, fIn.Height)
					node.ConnectPatch(nodePatch, filter.Weights[m])
				}
			}
		}
	}
}

func LogicConvolutionImport(inLayer *Layer, exLogic json.RawMessage) Logic {
	inLogic := u_json.DecodeGeneric[ExportLogicConvolution](exLogic)
	logic := &LogicConvolution{
		In:      inLogic.In.Import(),
		Layer:   inLayer,
		Filters: inLogic.Filters.Import(inLayer.Network),
	}

	for _, inMatrix := range inLogic.Stack {
		m := NodeMatrix{}
		for _, inVector := range inMatrix {
			mX := NodeVector{}
			for _, inNode := range inVector {
				node := &Node{
					Guid:      inNode.Guid,
					Activator: logic.In.Activator,
				}
				node.ConnectImport(inLayer.Network, inNode)
				inLayer.Network.Nodes.Append(node)
				mX.Append(node)
			}
			m.Append(mX)
		}
		inLayer.Stack.Append(m)
	}
	return logic
}

func (l *LogicConvolution) ApplyInstance(in *Instance) {
	if l.Layer.IsThread {
		tm := l.Layer.Network.Threads
		for _, matrix := range l.Layer.Stack {
			tm.Execute(&NodeMatrixTaskComputeValues{Matrix: matrix})
		}
		tm.Wait()
	} else {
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
	}
	l.In.Activator.ActivateLayer(l.Layer)
}

func (l *LogicConvolution) BackPropagateDelta() {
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
}

func (l *LogicConvolution) BackPropagateWeight() {
	learner := l.Layer.Network.Learner
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				for _, edge := range node.Inputs {
					edge.Weight.Add(-learner.Rate * node.Delta * edge.Input.Value)
				}
			}
		}
	}
}

type ExportLogicConvolutionInstruction struct {
	Activator ActivatorType           `json:"activator"`
	Filters   int                     `json:"filters"`
	Filter    ExportFilterInstruction `json:"filter"`
}

func (in ExportLogicConvolutionInstruction) Import() LogicConvolutionInstruction {
	return LogicConvolutionInstruction{
		Activator: in.Activator.Info().Import(),
		Filters:   in.Filters,
		Filter:    in.Filter.Import(),
	}
}

type ExportLogicConvolution struct {
	In      ExportLogicConvolutionInstruction `json:"in"`
	Filters ExportFilterList                  `json:"filters"`
	Stack   ExportNodeStack                   `json:"stack"`
}

func (l *LogicConvolution) Export() json.RawMessage {
	return u_json.Encode(ExportLogicConvolution{
		In:      l.In.Export(),
		Filters: l.Filters.Export(),
		Stack:   l.Layer.Stack.Export(),
	})
}

func (l *LogicConvolution) PrintContent() {
	l.Filters.Print()
	l.Layer.Stack.Print(&ValuePrinter{})
}

func (l *LogicConvolution) PrintDetails() string {
	return fmt.Sprintf("filter[%s] filters[%s] weights[%s] activator[%s] edges[%s] output[%s]",
		l.In.Filter.Shape().Cli(),
		l.Filters.Shape().Cli(),
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.In.Activator.Type().Cli(),
		l.Layer.Stack.EdgeMap().Shape().Cli(),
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
		l.In.Filter.Shape().Puml(),
		l.Filters.Shape().Puml(),
		l.Layer.Stack.WeightMap().Shape().Puml(),
		l.In.Activator.Type().Puml(),
		l.Layer.Stack.EdgeMap().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicConvolution) Type() LogicType {
	return LogicTypeConvolution
}
