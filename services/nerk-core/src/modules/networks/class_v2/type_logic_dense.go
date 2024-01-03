package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
)

const LogicTypeDense LogicType = "dense"

func LogicRegisterDense() {
	LogicRegister(LogicTypeInfo{
		Type:   LogicTypeDense,
		Color:  u_color.ColorGreen,
		Import: LogicDenseImport,
	})
}

type LogicDense struct {

	// Instruction.
	InActivator Activator
	InLength    int

	// Runtime.
	Layer *Layer
}

type LogicDenseExport struct {
}

func (l *LogicDense) Init(in *Layer) {
	l.Layer = in
	wg := &WeightGeneratorRange{Network: in.Network, Min: -.5, Max: +.5}

	// Generate node vector (as matrix).
	m := NodeMatrix{}
	mX := NodeVector{}
	for y := 0; y < l.InLength; y++ {
		node := &Node{
			Guid:      u_guid.NewShort(),
			Label:     LabelNewPixel(0, y),
			Activator: l.InActivator,
		}
		in.Network.Nodes.Append(node)
		mX.Append(node)
	}
	m.Append(mX)
	l.Layer.Stack.Append(m)

	// Connect to every node in every input layer.
	vector := l.Layer.Stack[0][0]
	for _, node := range vector {
		nodeBias := NodeBias()
		in.Network.Nodes.Append(nodeBias)
		node.ConnectInput(nodeBias, wg.New())
		for _, inLayer := range l.Layer.Inputs {
			for _, inMatrix := range inLayer.Stack {
				for _, inVector := range inMatrix {
					for _, inNode := range inVector {
						node.ConnectInput(inNode, wg.New())
					}
				}
			}
		}
	}
}

func LogicDenseImport(inLayer *Layer, exLogic json.RawMessage) Logic {
	inLogic := u_json.DecodeGeneric[ExportLogicDense](exLogic)
	logic := &LogicDense{
		InActivator: inLogic.Activator.Info().Import(),
		Layer:       inLayer,
	}

	m := NodeMatrix{}
	mX := NodeVector{}
	for _, inNode := range inLogic.Stack[0][0] {
		node := &Node{
			Guid:      inNode.Guid,
			Activator: logic.InActivator,
		}
		node.ConnectImport(inLayer.Network, inNode)
		inLayer.Network.Nodes.Append(node)
		mX.Append(node)
	}
	m.Append(mX)
	inLayer.Stack.Append(m)

	return logic
}

func (l *LogicDense) ApplyInstance(in *Instance) {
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
	l.InActivator.ActivateLayer(l.Layer)
}

func (l *LogicDense) BackPropagateDelta() {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				node.Delta = 0
				for _, edge := range node.Outputs {
					if edge.Weight == nil {
						continue
					}
					node.Delta += edge.Weight.Value * edge.Output.Delta * edge.Output.Activator.DeactivateValue(node.Value)
				}
			}
		}
	}
}

func (l *LogicDense) BackPropagateWeight() {
	vector := l.Layer.Stack[0][0]
	learner := l.Layer.Network.Learner
	for _, node := range vector {
		for _, edge := range node.Inputs {
			if edge.Weight == nil {
				continue
			}
			edge.Weight.Add(-learner.Rate * node.Delta * edge.Input.Value)
		}
	}
}

type ExportLogicDense struct {
	Activator ActivatorType   `json:"activator"`
	Stack     ExportNodeStack `json:"stack"`
}

func (l *LogicDense) Export() json.RawMessage {
	return u_json.Encode(ExportLogicDense{
		Activator: l.InActivator.Type(),
		Stack:     l.Layer.Stack.Export(),
	})
}

func (l *LogicDense) PrintContent() {
	vector := l.Layer.Stack[0][0]
	u_cli.PrintLn(fmt.Sprintf("  ↳ NodeVector... edges[%s] shape[%s]",
		vector.EdgeMap().Shape().Cli(),
		vector.Shape().Cli(),
	))
	vMax := vector.Length()
	vMaxLen := len(fmt.Sprintf("%d", vector.Length()-1))
	for v := 0; v < vMax; v++ {
		node := vector[v]
		u_cli.Print(fmt.Sprintf("    ↳ %s v[%s] d[%s]",
			u_cli.PrintPadLeft(vMaxLen, u_color.CliGrey(fmt.Sprintf("%d", v))),
			node.Value.CliString(6),
			node.Delta.CliString(6),
		))
		node.Inputs.PrintWeights(128)
		if v >= 12 {
			u_cli.PrintLn(fmt.Sprintf("    ↳ %s+ ",
				u_cli.PrintPadLeft(vMaxLen, u_color.CliGrey(fmt.Sprintf("%d", v))),
			))
			break
		}
	}
}

func (l *LogicDense) PrintDetails() string {
	return fmt.Sprintf("weights[%s] activator[%s] edges[%s] output[%s]",
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.InActivator.Type().Cli(),
		l.Layer.Stack.EdgeMap().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicDense) PumlDetails() string {
	return fmt.Sprintf(`weights: %s
activator: %s
edges: %s
output: %s`,
		l.Layer.Stack.WeightMap().Shape().Puml(),
		l.InActivator.Type().Puml(),
		l.Layer.Stack.EdgeMap().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicDense) Type() LogicType {
	return LogicTypeDense
}
