package net_02

import "nerk-core/src/common/utility/u_guid"

type Builder03 struct{}

func (b *Builder03) Build(in NetworkInstruction) *Network {
	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Learner: &Learner{Rate: 0.01, Decay: 1},
		Losser:  &LosserL2{},
	}

	n.LayerInput = LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InDepth: 1, InWidth: 28, InHeight: 28, InPadding: 2,
		},
	})

	LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicConvolution{
			InActivator: &ActivatorRelu{},
			InFilters:   2,
			InFilter:    FilterInstruction{Width: 3, Height: 3, Stride: 1},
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

func (b *Builder03) Export() ExportBuilder {
	return "Builder03"
}
