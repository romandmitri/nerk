package net_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_int"
)

const LogicTypeTruth LogicType = "truth"

func LogicRegisterTruth() {
	LogicRegister(LogicTypeInfo{
		Type:  LogicTypeTruth,
		Color: u_color.ColorGreenLight,
	})
}

type LogicTruth struct {

	// Instruction.
	InLabels LabelList

	// Runtime.
	Activator Activator
	Layer     *Layer
}

func (l *LogicTruth) Init(in *Layer) {
	l.Activator = &ActivatorEmpty{}
	l.Layer = in
	weightGenerator := &WeightGeneratorStatic{Value: 1}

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
		u_error.Throw("truth: inNodes.Length != InLabels.Length")
	}

	m := NodeMatrix{}
	mX := NodeVector{}
	for y, label := range l.InLabels {
		node := &Node{
			Guid:      u_guid.NewShort(),
			Label:     label,
			Activator: l.Activator,
		}
		node.ConnectInput(inNodes[y], weightGenerator.New())
		mX.Append(node)
	}
	m.Append(mX)
	l.Layer.Stack.Append(m)
}

func (l *LogicTruth) ApplyInstance(in *Instance) {
	vector := l.Layer.Stack[0][0]
	for _, node := range vector {
		node.Value = node.Inputs[0].Input.Value
	}
}

func (l *LogicTruth) BackPropagate() {
	instance := l.Layer.InstanceApply
	vector := l.Layer.Stack[0][0]
	for _, node := range vector {
		node.Delta = node.Value - l.ValueTruth(node.Label == instance.Label)
	}
}

func (l *LogicTruth) Export() ExportLogic {
	return struct {
		Activator ActivatorType   `json:"activator"`
		Weights   ExportWeightMap `json:"weights"`
		Stack     ExportNodeStack `json:"stack"`
	}{
		Activator: l.Activator.Type(),
		Weights:   l.Layer.Stack.WeightMap().Export(),
		Stack:     l.Layer.Stack.Export(),
	}
}

func (l *LogicTruth) PrintContent() {
	instance := l.Layer.InstanceApply
	vector := l.Layer.Stack[0][0]
	if instance == nil {
		return
	}
	u_cli.PrintLn(fmt.Sprintf("  ↳ NodeVector... edges[%s] shape[%s] output[%s] truth[%s] is[%s]",
		vector.EdgeCounter().Shape().Cli(),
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
}

func (l *LogicTruth) PrintDetails() string {
	return fmt.Sprintf("weights[%s] edges[%s] labels[%s]",
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
		Shape(u_int.GetHuman(l.InLabels.Length())).Cli(),
	)
}

func (l *LogicTruth) PumlDetails() string {
	return fmt.Sprintf(`weights: %s
edges: %s
labels: %s`,
		l.Layer.Stack.WeightMap().Shape().Puml(),
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		Shape(u_int.GetHuman(l.InLabels.Length())).Puml(),
	)
}

func (l *LogicTruth) Type() LogicType {
	return LogicTypeTruth
}

func (l *LogicTruth) ValueTruth(is bool) Value {
	if is {
		return 1
	}
	return 0
}
