package mnist_02

import "nerk-core/src/common/utility/u_guid"

const BuilderType01 BuilderType = "builder-01"

type Builder01 struct{}

func (b *Builder01) Build(in NetworkInstruction) *Network {

	// Results
	// #1 Test: 94.85%

	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Nodes:   NodeMap{},
		Weights: WeightMap{},
		Learner: &Learner{Rate: 0.01, Decay: 1},
		Losser:  &LosserL2{},
	}

	n.LayerInput = LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			In: LogicInputImageInstruction{Depth: 1, Width: 28, Height: 28, Padding: 0},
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

func (b *Builder01) Type() BuilderType {
	return BuilderType01
}
