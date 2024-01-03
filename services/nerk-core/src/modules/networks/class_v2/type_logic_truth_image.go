package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_json"
)

const LogicTypeTruthImage LogicType = "truth-image"

func LogicRegisterTruthImage() {
	LogicRegister(LogicTypeInfo{
		Type:   LogicTypeTruthImage,
		Color:  u_color.ColorCyan,
		Import: LogicTruthImageImport,
	})
}

type LogicTruthImageInstruction struct {
	Depth  int // # of channels
	Width  int
	Height int
}

type LogicTruthImage struct {
	// Instruction.
	In LogicTruthImageInstruction
	// Runtime.
	Activator Activator
	Layer     *Layer
}

func (l *LogicTruthImage) Init(in *Layer) {
	l.Activator = &ActivatorEmpty{}
	l.Layer = in
	wg := &WeightGeneratorStatic{Network: in.Network, Value: 1}

	depth := l.In.Depth
	width := l.In.Width
	height := l.In.Height

	// Gather input nodes from input layers.
	inNodes := NodeVector{}
	for _, inLayer := range l.Layer.Inputs {
		for _, inMatrix := range inLayer.Stack {
			for _, inVector := range inMatrix {
				for _, inNode := range inVector {
					inNodes.Append(inNode)
				}
			}
		}
	}

	if inNodes.Length() != depth*width*height {
		u_error.Throw("truth: inNodes.Length != InLabels.Length")
	}

	stack := NodeStackNew(depth, width, height)

	for d := 0; d < depth; d++ {
		for x := 0; x < width; x++ {
			for y := 0; y < height; y++ {
				node := stack[d][x][y]
				node.Activator = l.Activator
				nodeInput := inNodes[d*depth+x+y*width]
				node.ConnectInput(nodeInput, wg.New())
				in.Network.Nodes.Append(node)
			}
		}
	}

	l.Layer.Stack = stack
}

func LogicTruthImageImport(inLayer *Layer, exLogic json.RawMessage) Logic {
	// TODO: reidenzon - Confirm this behaves as expected!
	inLogic := u_json.DecodeGeneric[ExportLogicTruthImage](exLogic)
	logic := &LogicTruthImage{
		In:    LogicTruthImageInstruction{},
		Layer: inLayer,
	}
	for _, inMatrix := range inLogic.Stack {
		m := NodeMatrix{}
		for _, inVector := range inMatrix {
			mX := NodeVector{}
			for _, inNode := range inVector {
				node := &Node{
					Guid: inNode.Guid,
				}
				node.ConnectImport(inLayer.Network, inNode)
				inLayer.Network.Nodes.Append(node)
				mX.Append(node)
			}
			m.Append(mX)
		}
		inLayer.Stack.Append(m)
	}
	// TODO: reidenzon - Use the actual Instruction values!
	logic.In.Depth = inLayer.Stack.Depth()
	logic.In.Width = inLayer.Stack.Width()
	logic.In.Height = inLayer.Stack.Height()
	return logic
}

func (l *LogicTruthImage) ApplyInstance(in *Instance) {
	l.Layer.Stack.ApplyValues(in.Values, 0)
}

func (l *LogicTruthImage) BackPropagateDelta() {
	for _, matrix := range l.Layer.Stack {
		for _, vector := range matrix {
			for _, node := range vector {
				nodeInput := node.Inputs[0].Input
				node.Delta = nodeInput.Value - node.Value
			}
		}
	}
}
func (l *LogicTruthImage) BackPropagateWeight() {}

type ExportLogicTruthImage struct {
	Stack ExportNodeStack `json:"stack"`
}

func (l *LogicTruthImage) Export() json.RawMessage {
	return u_json.Encode(ExportLogicTruthImage{
		Stack: l.Layer.Stack.Export(),
	})
}

func (l *LogicTruthImage) PrintContent() {

	u_cli.PrintLn(fmt.Sprintf("↳ Output..."))

	stack := l.Layer.Stack

	xMax := stack.Width()
	yMax := stack.Height()
	yMaxLen := len(fmt.Sprintf("%d", yMax-1))

	printer := &ValuePrinter{
		IsRGB: stack.Depth() == 3,
	}

	for y := 0; y < yMax; y++ {
		u_cli.Print(fmt.Sprintf("  ↳ %s ",
			u_cli.PrintPadLeft(yMaxLen, u_color.CliGrey(fmt.Sprintf("%d", y))),
		))
		for d, matrix := range stack {
			u_cli.PrintOut("[")
			for x := 0; x < xMax; x++ {
				node := matrix[x][y]
				nodeInput := node.Inputs[0].Input
				printer.PrintDepth(nodeInput.Value, d)
			}
			u_cli.PrintOut("] ")
		}
		u_cli.PrintEnd("")
	}

	u_cli.PrintLn(fmt.Sprintf("↳ Truth..."))
	stack.Print(printer)
}

func (l *LogicTruthImage) PrintDetails() string {
	return fmt.Sprintf("input[%s] output[%s]",
		l.StringShapeInput().Cli(),
		l.Layer.Stack.Shape().Cli(),
	)
}

func (l *LogicTruthImage) PumlDetails() string {
	return fmt.Sprintf("input: %s\noutput: %s",
		l.StringShapeInput().Puml(),
		l.Layer.Stack.Shape().Puml(),
	)
}

func (l *LogicTruthImage) StringShapeInput() Shape {
	return Shape(fmt.Sprintf("%dx%d x%d",
		l.In.Width,
		l.In.Height,
		l.In.Depth,
	))
}

func (l *LogicTruthImage) Type() LogicType {
	return LogicTypeTruthImage
}
