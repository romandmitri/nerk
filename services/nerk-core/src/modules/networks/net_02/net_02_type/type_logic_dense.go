package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeDense LogicType = "dense"

func LogicRegisterDense() {
	LogicRegister(LogicTypeInfo{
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
	weightGenerator := &WeightGeneratorRange{Min: -.5, Max: +.5}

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
	vector := l.Layer.Stack[0][0]
	for _, node := range vector {
		nodeBias := &Node{Label: "bias", Value: 1, Activator: l.InActivator}
		node.ConnectInput(nodeBias, weightGenerator.New())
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

func (l *LogicDense) ApplyInstance(in *Instance) {
	vector := l.Layer.Stack[0][0]
	for _, node := range vector {
		node.Value = 0
		for _, edge := range node.Inputs {
			node.Value += Value(*edge.Weight) * edge.Input.Value
		}
	}
	l.InActivator.ActivateLayer(l.Layer)
}

func (l *LogicDense) BackPropagate() {
	vector := l.Layer.Stack[0][0]
	learner := l.Layer.Network.Learner

	// Compute deltas.
	for _, node := range vector {
		node.Delta = 0
		for _, edge := range node.Outputs {
			if edge.Weight == nil {
				continue
			}
			n1 := edge.Input // == node
			n2 := edge.Output
			node.Delta += Value(*edge.Weight) * n2.Delta * n2.Activator.DeactivateValue(n1.Value)
		}
	}

	// Adjust weights.
	for _, node := range vector {
		for _, edge := range node.Inputs {
			if edge.Weight == nil {
				continue
			}
			n1 := edge.Input
			n2 := edge.Output // == node
			*edge.Weight += Weight(-learner.Rate * n2.Delta * n1.Value)
		}
	}
}

func (l *LogicDense) PrintContent() {
	vector := l.Layer.Stack[0][0]
	u_cli.PrintLn(fmt.Sprintf("  ↳ NodeVector... edges[%s] shape[%s]",
		vector.EdgeCounter().Shape().Cli(),
		vector.Shape().Cli(),
	))
	vMax := vector.Length()
	vMaxLen := len(fmt.Sprintf("%d", vector.Length()-1))
	for v := 0; v < vMax; v++ {
		node := vector[v]
		u_cli.Print(fmt.Sprintf("    ↳ %s v[%s] d[%s]",
			u_cli.PrintPadLeft(vMaxLen, u_color.CliGrey(fmt.Sprintf("%d", v))),
			node.Value.CliString(),
			node.Delta.CliString(),
		))
		node.Inputs.PrintWeights()
	}
}

func (l *LogicDense) PrintDetails() string {
	return fmt.Sprintf("weights[%s] activator[%s] edges[%s] output[%s]",
		l.Layer.Stack.WeightCounter().Shape().Cli(),
		l.InActivator.Type().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicDense) PumlDetails() string {
	return fmt.Sprintf(`weights: %s
activator: %s
edges: %s
output: %s`,
		l.Layer.Stack.WeightCounter().Shape().Puml(),
		l.InActivator.Type().Puml(),
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicDense) Type() LogicType {
	return LogicTypeDense
}
