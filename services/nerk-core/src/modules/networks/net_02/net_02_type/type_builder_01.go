package net_02_type

import "nerk-core/src/common/utility/u_guid"

type Builder01 struct{}

func (b *Builder01) Build(in NetworkInstruction) *Network {
	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Learner: &Learner{Rate: 0.01},
		Losser:  &LosserL2{},
	}

	n.LayerInput = LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InDepth: 1, InWidth: 28, InHeight: 28, InPadding: 0,
		},
	})

	LayerNew(n, "Dense #1", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicDense{
			InActivator: &ActivatorSigmoid{},
			InLength:    20,
		},
	})

	LayerNew(n, "Dense #2", LayerNewInstruction{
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
