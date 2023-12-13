package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_int"
)

const LogicTypeTruth LogicType = "truth"

func LogicRegisterTruth() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeTruth,
		Color: u_color.ColorGreenLight,
	})
}

type LogicTruth struct {

	// Instruction.
	InLabels LabelList

	// Runtime.
	Layer *Layer
}

func (l *LogicTruth) Init(in *Layer) {
	l.Layer = in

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
			Label: label,
			Delta: 0,
		}
		node.ConnectInput(inNodes[y], nil)
		mX.Append(node)
	}
	m.Append(mX)
	l.Layer.Stack.Append(m)
}

func (l *LogicTruth) ApplyInstance(in *Instance) {
	mX := l.Layer.Stack[0][0]
	for _, node := range mX {
		if node.Label == in.Label {
			node.Value = 1
		} else {
			node.Value = 0
		}
	}
}

func (l *LogicTruth) BackPropagate() {
	// Delta never changes from 0.
	// No weights to compute.
}

func (l *LogicTruth) PrintContent() {
	l.Layer.Stack.Print()
}

func (l *LogicTruth) PrintDetails() string {
	return fmt.Sprintf("weights[%s] edges[%s] labels[%s]",
		l.Layer.Stack.WeightCounter().Shape().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
		Shape(u_int.GetHuman(l.InLabels.Length())).Cli(),
	)
}

func (l *LogicTruth) PumlDetails() string {
	return fmt.Sprintf(`weights: %s
edges: %s
labels: %s`,
		l.Layer.Stack.WeightCounter().Shape().Puml(),
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		Shape(u_int.GetHuman(l.InLabels.Length())).Puml(),
	)
}

func (l *LogicTruth) Type() LogicType {
	return LogicTypeTruth
}
