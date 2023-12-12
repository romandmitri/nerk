package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_int"
)

const LogicTypeDense LogicType = "dense"

func LogicRegisterDense() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeDense,
		Color: u_color.ColorGreen,
	})
}

type LogicDense struct {

	// Instruction.
	InActivator Activator
	InLength    int

	// Runtime.
	Layer *Layer
}

func (l *LogicDense) Init(in *Layer) {
	l.Layer = in
	weightGenerator := &WeightGeneratorRange{Min: -1, Max: +1}

	// Generate node vector (as matrix).
	m := NodeMatrix{}
	mX := NodeVector{}
	for y := 0; y < l.InLength; y++ {
		node := &Node{
			Label:     LabelNewPixel(0, y),
			Activator: l.InActivator,
		}
		mX.Append(node)
	}
	m.Append(mX)
	l.Layer.Stack.Append(m)

	// Connect to every node in every input layer.
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.ConnectInput(NodeBias(), weightGenerator.New())
				for _, inLayer := range l.Layer.Inputs {
					for _, inMatrix := range inLayer.Stack {
						for _, inVector := range inMatrix {
							for _, inNode := range inVector {
								node.ConnectInput(inNode, weightGenerator.New())
							}
						}
					}
				}
			}
		}
	}
}

func (l *LogicDense) ApplyInstance(in *Instance) {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Value = 0
				for _, edge := range node.Inputs {
					node.Value += Value(*edge.Weight) * edge.Input.Value
				}
				node.Value = node.Activator.Activate(node.Value)
			}
		}
	}
}

func (l *LogicDense) PrintContent() {
	l.Layer.Stack.Print()
}

func (l *LogicDense) PrintDetails() string {
	return fmt.Sprintf("edges[%s] output[%s]",
		Shape(u_int.GetHuman(l.Layer.Stack.EdgeCount())).Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicDense) PumlDetails() string {
	return fmt.Sprintf(`edges: %s
output: %s`,
		Shape(u_int.GetHuman(l.Layer.Stack.EdgeCount())).Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicDense) Type() LogicType {
	return LogicTypeDense
}
