package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
)

const LogicTypePoolMax LogicType = "pool-max"

func LogicRegisterPoolMax() {
	LogicRegister(LogicTypeInfo{
		Type:   LogicTypePoolMax,
		Color:  u_color.ColorRed,
		Import: LogicPoolMaxImport,
	})
}

type LogicPoolMax struct {

	// Instruction.
	InFilter FilterInstruction

	// Runtime.
	Activator Activator
	Layer     *Layer
}

func (l *LogicPoolMax) Init(in *Layer) {
	l.Activator = &ActivatorEmpty{}
	l.Layer = in
	weightGenerator := &WeightGeneratorStatic{Network: in.Network, Value: 0}
	fIn := l.InFilter
	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			m := NodeMatrix{}
			xMax := fIn.Xmax(inMatrix.Width())
			yMax := fIn.Ymax(inMatrix.Height())
			for x := 0; x < xMax; x++ {
				mX := NodeVector{}
				for y := 0; y < yMax; y++ {
					node := &Node{
						Guid:      u_guid.NewShort(),
						Label:     LabelNewPixel(x, y),
						Activator: l.Activator,
					}
					weightMatrix := WeightMatrixNew(fIn.Width, fIn.Height, weightGenerator)
					nodePatch := inMatrix.NodePatch(x*fIn.Stride, y*fIn.Stride, fIn.Width, fIn.Height)
					node.ConnectPatch(nodePatch, weightMatrix)
					in.Network.Nodes.Append(node)
					mX.Append(node)
				}
				m.Append(mX)
			}
			l.Layer.Stack.Append(m)
		}
	}
}

func LogicPoolMaxImport(inLayer *Layer, exLogic json.RawMessage) Logic {
	inLogic := u_json.DecodeGeneric[ExportLogicPoolMax](exLogic)
	logic := &LogicPoolMax{
		InFilter:  inLogic.InFilter.Import(),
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

func (l *LogicPoolMax) ApplyInstance(in *Instance) {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				var nodeMax *Node
				for _, edge := range node.Inputs {
					if nodeMax == nil || edge.Input.Value > nodeMax.Value {
						nodeMax = edge.Input
					}
				}
				node.Value = nodeMax.Value
				for _, edge := range node.Inputs {
					if edge.Input == nodeMax {
						edge.Weight.Value = 1
					} else {
						edge.Weight.Value = 0
					}
				}
			}
		}
	}
}

func (l *LogicPoolMax) BackPropagateDelta() {
	// https://datascience.stackexchange.com/questions/11699/backprop-through-max-pooling-layers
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

func (l *LogicPoolMax) BackPropagateWeight() {}

type ExportLogicPoolMax struct {
	InFilter  ExportFilterInstruction `json:"filter"`
	Activator ActivatorType           `json:"activator"`
	Stack     ExportNodeStack         `json:"stack"`
}

func (l *LogicPoolMax) Export() json.RawMessage {
	return u_json.Encode(ExportLogicPoolMax{
		InFilter:  l.InFilter.Export(),
		Activator: l.Activator.Type(),
		Stack:     l.Layer.Stack.Export(),
	})
}

func (l *LogicPoolMax) PrintContent() {
	l.Layer.Stack.Print(&ValuePrinter{})
}

func (l *LogicPoolMax) PrintDetails() string {
	return fmt.Sprintf("filter[%s] weights[%s] edges[%s] output[%s]",
		l.InFilter.Shape().Cli(),
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.Layer.Stack.EdgeMap().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicPoolMax) PumlDetails() string {
	return fmt.Sprintf(`filter: %s
weights: %s,
edges: %s
output: %s`,
		l.InFilter.Shape().Puml(),
		l.Layer.Stack.WeightMap().Shape().Puml(),
		l.Layer.Stack.EdgeMap().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicPoolMax) Type() LogicType {
	return LogicTypePoolMax
}
