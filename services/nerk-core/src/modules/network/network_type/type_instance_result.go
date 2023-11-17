package network_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
)

type InstanceResult struct {
	IsCorrect bool

	LabelOutput Label
	LabelTruth  Label

	Loss Loss
}

type InstanceResultNewInstruction struct {
	Network *Network
}

func InstanceResultNew(in InstanceResultNewInstruction) *InstanceResult {
	result := &InstanceResult{}

	layerOutput := in.Network.Layers.GetLayer(LayerTypeOutput)
	layerTruth := in.Network.Layers.GetLayer(LayerTypeTruth)

	result.LabelOutput = layerOutput.Nodes.NodeWithMaxValue().Label
	result.LabelTruth = layerTruth.Nodes.NodeWithMaxValue().Label

	result.IsCorrect = result.LabelOutput == result.LabelTruth
	result.Loss = in.Network.Losser.ComputeLoss(layerOutput, layerTruth)

	return result
}

func (r *InstanceResult) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ InstanceResult... output[%s] truth[%s] loss[%s] is[%s]",
		r.LabelOutput.CliString(),
		r.LabelTruth.CliString(),
		u_color.CliRed(r.Loss.String()),
		u_bool.CliString(&r.IsCorrect),
	))
}
