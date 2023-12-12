package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeSoftmax LogicType = "softmax"

func LogicRegisterSoftmax() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeSoftmax,
		Color: u_color.ColorYellow,
	})
}

type LogicSoftmax struct {

	// Instruction.

	// Runtime.
	Layer *Layer
}

func (l *LogicSoftmax) Init(in *Layer) {
	l.Layer = in

	activator := &ActivatorSoftmax{}

	m := NodeMatrix{}
	mX := NodeVector{}

	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			for _, inVector := range inMatrix {
				for _, inNode := range inVector {
					node := &Node{
						Label:     inNode.Label,
						Activator: activator,
					}
					node.ConnectInput(inNode, nil)
					mX.Append(node)
				}
			}
		}
	}

	m.Append(mX)
	l.Layer.Stack.Append(m)
}

func (l *LogicSoftmax) ApplyInstance(in *Instance) {
	sum := Value(0)
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = node.Activator.Activate(node.Inputs[0].Input.Value)
				sum += node.Value
			}
		}
	}
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value /= sum
			}
		}
	}
}

func (l *LogicSoftmax) BackPropagate() {
	l.Layer.Stack.ComputeDeltas()
	//l.Layer.Stack.ComputeWeights() // No weights.
}

func (l *LogicSoftmax) PrintContent() {
	l.Layer.Stack.Print()
}

func (l *LogicSoftmax) PrintDetails() string {
	return fmt.Sprintf("weights[%s] edges[%s] output[%s]",
		l.Layer.Stack.WeightCounter().Shape().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicSoftmax) PumlDetails() string {
	return fmt.Sprintf(`weights: %s
edges: %s
output: %s`,
		l.Layer.Stack.WeightCounter().Shape().Puml(),
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicSoftmax) Type() LogicType {
	return LogicTypeSoftmax
}
