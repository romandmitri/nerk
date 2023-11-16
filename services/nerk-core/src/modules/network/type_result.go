package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type Result struct {
	IsCorrect bool

	LabelOutput Label
	LabelTruth  Label

	Loss Value
}

type ResultNewInstruction struct {
	Network *Network
}

func ResultNew(in ResultNewInstruction) *Result {
	result := &Result{}

	layerOutput := in.Network.Layers.GetLayer(LayerTypeOutput)
	layerTruth := in.Network.Layers.GetLayer(LayerTypeTruth)

	result.LabelOutput = layerOutput.Nodes.NodeWithMaxValue().Label
	result.LabelTruth = layerTruth.Nodes.NodeWithMaxValue().Label

	result.IsCorrect = result.LabelOutput == result.LabelTruth
	result.Loss = in.Network.Losser.ComputeLoss(layerOutput, layerTruth)

	return result
}

func (r *Result) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ Result... label[%s] loss[%s] is[%s]",
		r.LabelOutput.CliString(),
		u_color.CliRed(r.Loss.String()),
		u_bool.CliString(&r.IsCorrect),
	))
}
