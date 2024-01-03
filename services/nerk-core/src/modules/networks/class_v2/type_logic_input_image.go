package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
)

const LogicTypeInputImage LogicType = "input-image"

func LogicRegisterInputImage() {
	LogicRegister(LogicTypeInfo{
		Type:   LogicTypeInputImage,
		Color:  u_color.ColorCyan,
		Import: LogicInputImageImport,
	})
}

type LogicInputImageInstruction struct {
	Depth   int // # of channels
	Width   int
	Height  int
	Padding int
}

type LogicInputImage struct {
	In    LogicInputImageInstruction
	Layer *Layer
}

func (l *LogicInputImage) Init(in *Layer) {
	l.Layer = in
	xMax := l.In.Width + l.In.Padding*2
	yMax := l.In.Height + l.In.Padding*2
	for d := 0; d < l.In.Depth; d++ {
		m := NodeMatrix{}
		for x := 0; x < xMax; x++ {
			mX := NodeVector{}
			for y := 0; y < yMax; y++ {
				node := &Node{
					Guid:  u_guid.NewShort(),
					Label: LabelNewPixel(x, y),
				}
				in.Network.Nodes.Append(node)
				mX.Append(node)
			}
			m.Append(mX)
		}
		l.Layer.Stack.Append(m)
	}
}

func LogicInputImageImport(inLayer *Layer, exLogic json.RawMessage) Logic {
	inLogic := u_json.DecodeGeneric[ExportLogicInputImage](exLogic)
	logic := &LogicInputImage{
		In: LogicInputImageInstruction{
			Padding: inLogic.Padding,
		},
		Layer: inLayer,
	}
	for _, matrix := range inLogic.Stack {
		m := NodeMatrix{}
		for _, vector := range matrix {
			mX := NodeVector{}
			for _, node := range vector {
				n := &Node{
					Guid: node.Guid,
				}
				inLayer.Network.Nodes.Append(n)
				mX.Append(n)
			}
			m.Append(mX)
		}
		inLayer.Stack.Append(m)
	}
	// TODO: reidenzon - Use the actual Instruction values!
	logic.In.Depth = inLayer.Stack.Depth()
	logic.In.Width = inLayer.Stack.Width() - 2*inLogic.Padding
	logic.In.Height = inLayer.Stack.Height() - 2*inLogic.Padding
	logic.In.Padding = inLogic.Padding
	return logic
}

func (l *LogicInputImage) ApplyInstance(in *Instance) {
	l.Layer.Stack.ApplyValues(in.Values, l.In.Padding)
}

func (l *LogicInputImage) BackPropagateDelta()  {}
func (l *LogicInputImage) BackPropagateWeight() {}

type ExportLogicInputImage struct {
	Padding int             `json:"padding"`
	Stack   ExportNodeStack `json:"stack"`
}

func (l *LogicInputImage) Export() json.RawMessage {
	return u_json.Encode(ExportLogicInputImage{
		Padding: l.In.Padding,
		Stack:   l.Layer.Stack.Export(),
	})
}

func (l *LogicInputImage) PrintContent() {

	stack := l.Layer.Stack

	xMax := stack.Width()
	yMax := stack.Height()
	yMaxLen := len(fmt.Sprintf("%d", yMax-1))

	printer := &ValuePrinter{
		IsRGB: stack.Depth() == 3,
	}

	// TODO: reidenzon - Combine this with the Channels stack?!
	if printer.IsRGB {
		u_cli.PrintLn(fmt.Sprintf("↳ Image..."))
		for y := 0; y < yMax; y++ {
			u_cli.Print(fmt.Sprintf("  ↳ %s ",
				u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
			))
			u_cli.PrintOut("[")
			for x := 0; x < xMax; x++ {
				vR := stack[0][x][y].Value
				vG := stack[1][x][y].Value
				vB := stack[2][x][y].Value
				printer.PrintRGB(vR, vG, vB)
			}
			u_cli.PrintOut("] ")
			u_cli.PrintEnd("")
		}
	}

	u_cli.PrintLn(fmt.Sprintf("↳ Channels..."))
	stack.Print(printer)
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
		l.In.Width,
		l.In.Height,
		l.In.Padding,
		l.In.Depth,
	))
}

func (l *LogicInputImage) Type() LogicType {
	return LogicTypeInputImage
}
