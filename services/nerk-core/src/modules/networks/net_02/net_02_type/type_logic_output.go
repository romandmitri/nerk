package net_02_type

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
)

const LogicTypeOutput LogicType = "output"

func LogicRegisterOutput() {
	LogicRegister(LogicTypeInfo{
		Type:  LogicTypeOutput,
		Color: u_color.ColorGreen,
	})
}

type LogicOutput struct {

	// Instruction.
	InLabels LabelList

	// Runtime.
	Layer *Layer
}

func (l *LogicOutput) Init(in *Layer) {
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
		u_error.Throw("output: inNodes.Length != InLabels.Length")
	}

	m := NodeMatrix{}
	mX := NodeVector{}
	for y, label := range l.InLabels {
		node := &Node{
			Label: label,
		}
		node.ConnectInput(inNodes[y], nil)
		mX.Append(node)
	}
	m.Append(mX)
	l.Layer.Stack.Append(m)
}

func (l *LogicOutput) ApplyInstance(in *Instance) {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = node.Inputs[0].Input.Value
			}
		}
	}
}
