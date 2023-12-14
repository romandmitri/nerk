package net_02_type

import "nerk-core/src/common/utility/u_guid"

type Builder04 struct{}

func (b *Builder04) Build(in NetworkInstruction) *Network {
	// TODO: reidenzon - Initial weights borrowed from here to confirm maths.
	// https://docs.google.com/spreadsheets/d/135jBBOzy2bSql9YZoVdanD9x7pj_zUnjPOXRQOQrCJU/edit#gid=0

	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Learner: &Learner{Rate: 0.012},
		Losser:  &LosserL2{},
	}

	n.LayerInput = LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InDepth: 1, InWidth: 28, InHeight: 28, InPadding: 2,
		},
	})

	//LayerNew(n, "Pool (Max)", LayerNewInstruction{
	//	Inputs: n.LayersLast(),
	//	Logic: &LogicPoolMax{
	//		InFilter: FilterInstructionNew(2),
	//	},
	//})

	LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicConvolution{
			//InActivator: &ActivatorRelu{},
			InActivator: &ActivatorSigmoid{},
			InFilters:   16,
			InFilter:    FilterInstruction{Width: 3, Height: 3, Stride: 1},
		},
	})

	LayerNew(n, "Pool (Max)", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicPoolMax{
			InFilter: FilterInstructionNew(2),
		},
	})

	LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicConvolution{
			//InActivator: &ActivatorRelu{},
			InActivator: &ActivatorSigmoid{},
			InFilters:   8,
			InFilter:    FilterInstruction{Width: 3, Height: 3, Stride: 1},
		},
	})

	LayerNew(n, "Pool (Max)", LayerNewInstruction{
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
