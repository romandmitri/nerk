package net_02

import "nerk-core/src/common/utility/u_guid"

type Builder05 struct{}

func (b *Builder05) Build(in NetworkInstruction) *Network {

	// Results
	// #1 Test: __%

	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Learner: &Learner{Rate: 0.02, Decay: 0.98},
		Losser:  &LosserL2{},
	}

	n.LayerInput = LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InDepth: 1, InWidth: 28, InHeight: 28, InPadding: 0,
		},
	})

	in21 := LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: LayerList{n.LayerInput},
		Logic: &LogicConvolution{
			InActivator: &ActivatorSigmoid{},
			InFilters:   4,
			InFilter:    FilterInstruction{Width: 7, Height: 7, Stride: 2},
		},
	})

	LayerNew(n, "Convolution", LayerNewInstruction{
		//Inputs: n.LayersLast(),
		Inputs: LayerList{n.LayerInput, in21},
		Logic: &LogicConvolution{
			InActivator: &ActivatorSigmoid{},
			InFilters:   4,
			InFilter:    FilterInstruction{Width: 5, Height: 5, Stride: 2},
		},
	})

	LayerNew(n, "Pool", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicPoolMax{
			InFilter: FilterInstructionNew(2),
		},
	})

	LayerNew(n, "Dense", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicDense{
			InActivator: &ActivatorSoftmax{},
			InLength:    10,
		},
	})

	n.LayerTruth = LayerNew(n, "Truth", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicTruth{
			InLabels: LabelListNew(0, 9),
		},
	})

	return n
}

func (b *Builder05) Export() ExportBuilder {
	return "Builder05"
}
