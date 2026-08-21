package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_int"
	"nerk-core/src/common/utility/u_json"
)

const LogicTypeTruthLabel LogicType = "truth-label"

func LogicRegisterTruthLabel() {
	LogicRegister(LogicTypeInfo{
		Type:   LogicTypeTruthLabel,
		Color:  u_color.ColorGreenLight,
		Import: LogicTruthLabelImport,
	})
}

type LogicTruthLabel struct {

	// Instruction.
	InLabels LabelList

	// Runtime.
	Activator Activator
	Layer     *Layer
}

func (l *LogicTruthLabel) Init(in *Layer) {
	l.Activator = &ActivatorEmpty{}
	l.Layer = in
	wg := &WeightGeneratorStatic{Network: in.Network, Value: 1}

	// Gather input nodes from input layers.
	inNodes := NodeVector{}
	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			for _, inVector := range inMatrix {
				for _, inNode := range inVector {
					inNodes.Append(inNode)
				}
			}
		}
	}

	if inNodes.Length() != l.InLabels.Length() {
		u_error.Throw("LogicTruthLabel: inNodes.Length != InLabels.Length")
	}

	// TODO: reidenzon - Use stack=NodeStackNew(1,1,l.InLabels.Length() instead?!

	m := NodeMatrix{}
	mX := NodeVector{}
	for y, label := range l.InLabels {
		node := &Node{
			Guid:      u_guid.NewShort(),
			Label:     label,
			Activator: l.Activator,
		}
		node.ConnectInput(inNodes[y], wg.New())
		in.Network.Nodes.Append(node)
		mX.Append(node)
	}
	m.Append(mX)
	l.Layer.Stack.Append(m)
}

func LogicTruthLabelImport(inLayer *Layer, exLogic json.RawMessage) Logic {
	inLogic := u_json.DecodeGeneric[ExportLogicTruthLabel](exLogic)
	logic := &LogicTruthLabel{
		InLabels:  inLogic.Labels,
		Activator: inLogic.Activator.Info().Import(),
		Layer:     inLayer,
	}
	for _, inMatrix := range inLogic.Stack {
		m := NodeMatrix{}
		for _, inVector := range inMatrix {
			mX := NodeVector{}
			for y, inNode := range inVector {
				node := &Node{
					Guid:      inNode.Guid,
					Label:     logic.InLabels[y],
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

func (l *LogicTruthLabel) ApplyInstance(in *Instance) {
	vector := l.Layer.Stack[0][0]
	for _, node := range vector {
		node.Value = node.Inputs[0].Input.Value
	}
}

func (l *LogicTruthLabel) BackPropagateDelta() {
	instance := l.Layer.InstanceApply
	vector := l.Layer.Stack[0][0]
	for _, node := range vector {
		node.Delta = node.Value - l.ValueTruth(node.Label == instance.Label)
	}
}

func (l *LogicTruthLabel) BackPropagateWeight() {}

type ExportLogicTruthLabel struct {
	Activator ActivatorType   `json:"activator"`
	Labels    LabelList       `json:"labels"`
	Stack     ExportNodeStack `json:"stack"`
}

func (l *LogicTruthLabel) Export() json.RawMessage {
	return u_json.Encode(ExportLogicTruthLabel{
		Activator: l.Activator.Type(),
		Labels:    l.InLabels,
		Stack:     l.Layer.Stack.Export(),
	})
}

func (l *LogicTruthLabel) PrintContent() {
	instance := l.Layer.InstanceApply
	vector := l.Layer.Stack[0][0]
	if instance == nil {
		return
	}
	u_cli.PrintLn(fmt.Sprintf("  ↳ NodeVector... edges[%s] shape[%s] output[%s] truth[%s] is[%s]",
		vector.EdgeMap().Shape().Cli(),
		vector.Shape().Cli(),
		instance.Result.LabelOutput.Cli(),
		instance.Result.LabelTruth.Cli(),
		u_bool.CliString(&instance.Result.IsCorrect),
	))
	vMax := vector.Length()
	vMaxLen := len(fmt.Sprintf("%d", vector.Length()-1))
	for v := 0; v < vMax; v++ {
		node := vector[v]
		u_cli.PrintLn(fmt.Sprintf("    ↳ %s [%s][%s]-[%s] => [%s]",
			u_cli.PrintPadLeft(vMaxLen, u_color.CliGrey(fmt.Sprintf("%d", v))),
			node.Value.CliString(2),
			l.ValueTruth(node.Label == instance.Result.LabelOutput).CliPixel(),
			l.ValueTruth(node.Label == instance.Result.LabelTruth).CliPixel(),
			node.Delta.CliString(3),
		))
	}

	l.Layer.Network.LayerInput.Print()
}

func (l *LogicTruthLabel) PrintDetails() string {
	return fmt.Sprintf("weights[%s] edges[%s] labels[%s]",
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.Layer.Stack.EdgeMap().Shape().Cli(),
		Shape(u_int.GetHuman(l.InLabels.Length())).Cli(),
	)
}

func (l *LogicTruthLabel) PumlDetails() string {
	return fmt.Sprintf(`weights: %s
edges: %s
labels: %s`,
		l.Layer.Stack.WeightMap().Shape().Puml(),
		l.Layer.Stack.EdgeMap().Shape().Puml(),
		Shape(u_int.GetHuman(l.InLabels.Length())).Puml(),
	)
}

func (l *LogicTruthLabel) Type() LogicType {
	return LogicTypeTruthLabel
}

func (l *LogicTruthLabel) ValueTruth(is bool) Value {
	if is {
		return 1
	}
	return 0
}
