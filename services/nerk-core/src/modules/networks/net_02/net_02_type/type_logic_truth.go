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
	Layer *Layer
}

func (l *LogicTruth) Init(in *Layer) {
	l.Layer = in
	m := NodeMatrix{}
	mX := NodeVector{}
	for _, label := range l.InLabels {
		node := &Node{
			Layer: l.Layer,
			Label: label,
		}
		mX.Append(node)
	}
	m.Append(mX)
	l.Layer.Stack.Append(m)
}

func (l *LogicTruth) ApplyInstance(in *Instance) {
	s := l.Layer.Stack
	mX := s[0][0]
	for _, node := range mX {
		if node.Label == in.Label {
			node.Value = 1
		} else {
			node.Value = 0
		}
	}
}

func (l *LogicTruth) PrintContent() {
	l.Layer.Stack.Print()
}

func (l *LogicTruth) PrintDetails() string {
	return fmt.Sprintf("")
}

func (l *LogicTruth) PumlDetails() string {
	return fmt.Sprintf(`labels: %d`,
		l.InLabels.Length(),
	)
}

func (l *LogicTruth) Type() LogicType {
	return LogicTypeTruth
}
