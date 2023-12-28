package class_v1_type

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

func InstanceResultNew(network *Network) *InstanceResult {
	result := &InstanceResult{}

	layerOutput := network.Layers.GetLayer(LayerTypeOutput)
	layerTruth := network.Layers.GetLayer(LayerTypeTruth)

	result.LabelOutput = layerOutput.Nodes.NodeWithMaxValue().Label
	result.LabelTruth = layerTruth.Nodes.NodeWithMaxValue().Label

	result.IsCorrect = result.LabelOutput == result.LabelTruth
	result.Loss = network.Losser.ComputeLoss(layerOutput, layerTruth)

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
