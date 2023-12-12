package net_02_type

import (
	"fmt"
	"math"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypePooling LogicType = "pooling"

func LogicRegisterPooling() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypePooling,
		Color: u_color.ColorRed,
	})
}

type LogicPooling struct {

	// Instruction.
	InFilter FilterInstruction

	// Runtime.
	Layer *Layer
}

func (l *LogicPooling) Init(in *Layer) {
	l.Layer = in
	fIn := l.InFilter
	weightMatrix := WeightMatrixNew(fIn.Width, fIn.Height, &WeightGeneratorNil{})
	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			m := NodeMatrix{}
			xMax := fIn.Xmax(inMatrix.Width())
			yMax := fIn.Ymax(inMatrix.Height())
			for x := 0; x < xMax; x++ {
				mX := NodeVector{}
				for y := 0; y < yMax; y++ {
					node := &Node{
						Label: LabelNewPixel(x, y),
					}
					nodePatch := inMatrix.NodePatch(x*fIn.Stride, y+fIn.Stride, fIn.Width, fIn.Height)
					node.ConnectPatch(nodePatch, weightMatrix)
					mX.Append(node)
				}
				m.Append(mX)
			}
			l.Layer.Stack.Append(m)
		}
	}
}

func (l *LogicPooling) ApplyInstance(in *Instance) {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				// TODO: reidenzon - Abstract into a Pooler interface?!
				node.Value = 0
				for _, edge := range node.Inputs {
					node.Value = Value(math.Max(node.Value.Float64(), edge.Input.Value.Float64()))
				}
			}
		}
	}
}

func (l *LogicPooling) BackPropagate() {

}

func (l *LogicPooling) PrintContent() {
	l.Layer.Stack.Print()
}

func (l *LogicPooling) PrintDetails() string {
	return fmt.Sprintf("filter[%s] weights[%s] edges[%s] output[%s]",
		l.InFilter.Shape().Cli(),
		l.Layer.Stack.WeightCounter().Shape().Cli(),
		l.Layer.Stack.EdgeCounter().Shape().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicPooling) PumlDetails() string {
	return fmt.Sprintf(`filter: %s
weights: %s,
edges: %s
output: %s`,
		l.InFilter.Shape().Puml(),
		l.Layer.Stack.WeightCounter().Shape().Puml(),
		l.Layer.Stack.EdgeCounter().Shape().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicPooling) Type() LogicType {
	return LogicTypePooling
}
