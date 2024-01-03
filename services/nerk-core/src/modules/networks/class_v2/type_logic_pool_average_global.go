package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
)

// https://www.kdnuggets.com/diving-into-the-pool-unraveling-the-magic-of-cnn-pooling-layers

const LogicTypePoolAverageGlobal LogicType = "pool-average-global"

func LogicRegisterPoolAverageGlobal() {
	LogicRegister(LogicTypeInfo{
		Type:   LogicTypePoolAverageGlobal,
		Color:  u_color.ColorRed,
		Import: LogicPoolAverageGlobalImport,
	})
}

type LogicPoolAverageGlobal struct {
	// Runtime.
	Activator Activator
	Layer     *Layer
}

func (l *LogicPoolAverageGlobal) Init(in *Layer) {
	l.Activator = &ActivatorEmpty{}
	l.Layer = in

	nTotal := Value(0)
	for _, inLayer := range l.Layer.Inputs {
		inStack := inLayer.Stack
		nTotal += Value(inStack.Depth() * inStack.Width() * inStack.Height())
	}

	weightGenerator := &WeightGeneratorStatic{Network: in.Network, Value: 1 / nTotal}

	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			m := make(NodeMatrix, 1)
			m[0] = make(NodeVector, 1)
			node := &Node{
				Guid:      u_guid.NewShort(),
				Label:     LabelNewPixel(0, 0),
				Activator: l.Activator,
			}
			weightMatrix := WeightMatrixNew(inMatrix.Width(), inMatrix.Height(), weightGenerator)
			node.ConnectPatch(inMatrix, weightMatrix)
			in.Network.Nodes.Append(node)
			m[0][0] = node
			l.Layer.Stack.Append(m)
		}
	}
}

func LogicPoolAverageGlobalImport(inLayer *Layer, exLogic json.RawMessage) Logic {
	// TODO: reidenzon - Confirm this behaves as expected!
	inLogic := u_json.DecodeGeneric[ExportLogicPoolAverageGlobal](exLogic)
	logic := &LogicPoolAverageGlobal{
		Activator: inLogic.Activator.Info().Import(),
		Layer:     inLayer,
	}
	for _, inMatrix := range inLogic.Stack {
		m := NodeMatrix{}
		for _, inVector := range inMatrix {
			mX := NodeVector{}
			for _, inNode := range inVector {
				node := &Node{
					Guid:      inNode.Guid,
					Activator: logic.Activator,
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

func (l *LogicPoolAverageGlobal) ApplyInstance(in *Instance) {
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

func (l *LogicPoolAverageGlobal) BackPropagateDelta() {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Delta = 0
				for _, edge := range node.Outputs {
					if edge.Weight == nil {
						continue
					}
					out := edge.Output
					node.Delta += edge.Weight.Value * out.Delta * out.Activator.DeactivateValue(node.Value)
				}
			}
		}
	}
}

func (l *LogicPoolAverageGlobal) BackPropagateWeight() {}

type ExportLogicPoolAverageGlobal struct {
	InFilter  ExportFilterInstruction `json:"filter"`
	Activator ActivatorType           `json:"activator"`
	Stack     ExportNodeStack         `json:"stack"`
}

func (l *LogicPoolAverageGlobal) Export() json.RawMessage {
	return u_json.Encode(ExportLogicPoolAverageGlobal{
		Activator: l.Activator.Type(),
		Stack:     l.Layer.Stack.Export(),
	})
}

func (l *LogicPoolAverageGlobal) PrintContent() {
	stack := l.Layer.Stack

	if stack.Depth() > 10 {
		stack.Print(&ValuePrinter{})
		return
	}

	u_cli.PrintLn(fmt.Sprintf("  ↳ NodeMatrix... edges[%s] shape[%s]",
		stack.EdgeMap().Shape().Cli(),
		stack.Shape().Cli(),
	))

	mMax := stack.Depth()
	mMaxLen := len(fmt.Sprintf("%d", mMax-1))
	for m, matrix := range stack {
		node := matrix[0][0]
		u_cli.Print(fmt.Sprintf("    ↳ %s %s v[%s] d[%s]",
			u_cli.PrintPadLeft(mMaxLen, u_color.CliGrey(fmt.Sprintf("%d", m))),
			node.Value.CliPixel(),
			node.Value.CliString(6),
			node.Delta.CliString(6),
		))
		u_cli.PrintEnd("")
		//node.Inputs.PrintWeights()
	}
}

func (l *LogicPoolAverageGlobal) PrintDetails() string {
	return fmt.Sprintf("weights[%s] edges[%s] output[%s]",
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.Layer.Stack.EdgeMap().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicPoolAverageGlobal) PumlDetails() string {
	return fmt.Sprintf(`weights: %s,
edges: %s
output: %s`,
		l.Layer.Stack.WeightMap().Shape().Puml(),
		l.Layer.Stack.EdgeMap().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicPoolAverageGlobal) Type() LogicType {
	return LogicTypePoolAverageGlobal
}
