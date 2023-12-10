package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

const LogicTypeTruth LogicType = "truth"

func LogicTruthRegister() {
	LogicTypeRegister(LogicTypeInfo{
		Type:  LogicTypeTruth,
		Color: u_color.ColorGreenLight,
	})
}

type LogicTruth struct {

	// Instruction.
	InLabels LabelList

	// Runtime.
	Layer  *Layer
	Vector NodeVector
}

func (l *LogicTruth) Init(in *Layer) {
	l.Layer = in
	l.Vector = NodeVectorNewFromLabels(in, l.InLabels)
}

func (l *LogicTruth) PumlDetails() string {
	return fmt.Sprintf(`labels: %d`,
		l.Vector.Length(),
	)
}

func (l *LogicTruth) Type() LogicType {
	return LogicTypeTruth
}
