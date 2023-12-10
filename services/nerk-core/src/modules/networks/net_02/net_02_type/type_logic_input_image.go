package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeInputImage LogicType = "input-image"

func LogicInputImageRegister() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeInputImage,
		Color: u_color.ColorCyan,
	})
}

type LogicInputImage struct {

	// Instruction.
	InStack NodeMatrixStackInstruction

	// Runtime.
	Layer *Layer
	Stack NodeMatrixStack
}

func (l *LogicInputImage) Init(in *Layer) {
	l.Layer = in
	l.InStack.Matrix.Layer = in
	l.Stack = NodeMatrixStackNew(l.InStack)
}

func (l *LogicInputImage) PumlDetails() string {
	return fmt.Sprintf(`input: %dx%d+%dp x%d 
output: %dx%d x%d`,
		l.InStack.Matrix.Width,
		l.InStack.Matrix.Height,
		l.InStack.Matrix.Padding,
		l.InStack.Depth,
		l.Stack.Width(),
		l.Stack.Height(),
		l.Stack.Depth(),
	)
}

func (l *LogicInputImage) Type() LogicType {
	return LogicTypeInputImage
}
