package net_02_type

import "nerk-core/src/common/utility/u_guid"

type Builder01 struct{}

func (b *Builder01) Build(in NetworkInstruction) *Network {
	n := &Network{
		Ctx:    in.Ctx,
		Guid:   u_guid.NewShort(),
		Losser: &LosserL2{},
	}

	layerInput := LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InDepth: 1, InWidth: 28, InHeight: 28, InPadding: 0,
		},
	})

	layer10 := LayerNew(n, "Dense #1", LayerNewInstruction{
		Inputs: LayerList{layerInput},
		Logic: &LogicDense{
			InActivator: &ActivatorSigmoid{},
			InLength:    20,
		},
	})

	layer20 := LayerNew(n, "Dense #2", LayerNewInstruction{
		Inputs: LayerList{layer10},
		Logic: &LogicDense{
			InActivator: &ActivatorEmpty{},
			InLength:    10,
		},
	})

	labels := LabelListNew(0, 9)

	layerOutput := LayerNew(n, "Output", LayerNewInstruction{
		Inputs: LayerList{layer20},
		Logic: &LogicOutput{
			InLabels: labels,
		},
	})

	layerTruth := LayerNew(n, "Truth", LayerNewInstruction{
		Inputs: LayerList{layerOutput},
		Logic: &LogicTruth{
			InLabels: labels,
		},
	})

	n.LayerInput = layerInput
	n.LayerOutput = layerOutput
	n.LayerTruth = layerTruth

	return n
}
