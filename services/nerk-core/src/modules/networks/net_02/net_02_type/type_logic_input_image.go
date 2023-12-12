package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeInputImage LogicType = "input-image"

func LogicRegisterInputImage() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeInputImage,
		Color: u_color.ColorCyan,
	})
}

type LogicInputImage struct {

	// Instruction.
	InDepth   int // # of channels
	InWidth   int
	InHeight  int
	InPadding int

	// Runtime.
	Layer *Layer
}

func (l *LogicInputImage) Init(in *Layer) {
	l.Layer = in
	xMax := l.InWidth + l.InPadding*2
	yMax := l.InHeight + l.InPadding*2
	for d := 0; d < l.InDepth; d++ {
		m := NodeMatrix{}
		for x := 0; x < xMax; x++ {
			mX := NodeVector{}
			for y := 0; y < yMax; y++ {
				node := &Node{
					Label: LabelNewPixel(x, y),
				}
				mX.Append(node)
			}
			m.Append(mX)
		}
		l.Layer.Stack.Append(m)
	}
}

func (l *LogicInputImage) ApplyInstance(in *Instance) {
	l.Layer.Stack.ApplyValues(in.Values, l.InPadding)
}

func (l *LogicInputImage) BackPropagate() {

}

func (l *LogicInputImage) PrintContent() {
	l.Layer.Stack.Print()
}

func (l *LogicInputImage) PrintDetails() string {
	return fmt.Sprintf("input[%s] output[%s]",
		l.StringShapeInput().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicInputImage) PumlDetails() string {
	return fmt.Sprintf("input: %s\noutput: %s",
		l.StringShapeInput().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicInputImage) StringShapeInput() Shape {
	return Shape(fmt.Sprintf("%dx%d +%d(p) x%d",
		l.InWidth,
		l.InHeight,
		l.InPadding,
		l.InDepth,
	))
}

func (l *LogicInputImage) Type() LogicType {
	return LogicTypeInputImage
}
