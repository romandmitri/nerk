package net_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
)

const LogicTypePoolMax LogicType = "pool-max"

func LogicRegisterPoolMax() {
	LogicRegister(LogicTypeInfo{
		Type:  LogicTypePoolMax,
		Color: u_color.ColorRed,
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
					weightMatrix := WeightMatrixNew(fIn.Width, fIn.Height, &WeightGeneratorStatic{Value: 0})
					nodePatch := inMatrix.NodePatch(x*fIn.Stride, y*fIn.Stride, fIn.Width, fIn.Height)
					node.ConnectPatch(nodePatch, weightMatrix)
					mX.Append(node)
				}
				m.Append(mX)
			}
			l.Layer.Stack.Append(m)
		}
	}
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

func (l *LogicPoolMax) BackPropagate() {
	// https://datascience.stackexchange.com/questions/11699/backprop-through-max-pooling-layers
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				// TODO: reidenzon - Use go routines!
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

func (l *LogicPoolMax) Export() ExportLogic {
	return struct {
		Activator ActivatorType   `json:"activator"`
		Stack     ExportNodeStack `json:"stack"`
	}{
		Activator: l.Activator.Type(),
		Stack:     l.Layer.Stack.Export(),
	}
}

func (l *LogicPoolMax) PrintContent() {
	l.Layer.Stack.Print()
}

func (l *LogicPoolMax) PrintDetails() string {
	return fmt.Sprintf("filter[%s] weights[%s] edges[%s] output[%s]",
		l.InFilter.Shape().Cli(),
		l.Layer.Stack.WeightMap().Shape().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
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
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicPoolMax) Type() LogicType {
	return LogicTypePoolMax
}
