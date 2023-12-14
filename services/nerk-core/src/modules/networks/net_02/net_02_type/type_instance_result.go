package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_cli"
)

type InstanceResult struct {
	IsCorrect bool

	LabelOutput Label
	LabelTruth  Label

	Loss Loss
}

func InstanceResultNew(n *Network) *InstanceResult {
	r := &InstanceResult{}

	r.LabelOutput = n.LayerTruth.NodeMax().Label
	r.LabelTruth = n.LayerTruth.InstanceApply.Label

	r.IsCorrect = r.LabelOutput == r.LabelTruth
	r.Loss = n.Losser.ComputeLoss(n)

	return r
}

func (r *InstanceResult) Print() {
	u_cli.PrintLn(fmt.Sprintf("  ↳ InstanceResult... output[%s] truth[%s] is[%s] loss[%s]",
		r.LabelOutput.Cli(),
		r.LabelTruth.Cli(),
		u_bool.CliString(&r.IsCorrect),
		r.Loss.Cli(),
	))
}
