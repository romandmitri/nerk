package mnist_02

import "nerk-core/src/common/utility/u_guid"

const BuilderType04 BuilderType = "builder-04"

type Builder04 struct{}

func (b *Builder04) Build(in NetworkInstruction) *Network {

	// Results
	// #1 Test: 97.88%
	// #2 Test: 98.02%

	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Nodes:   NodeMap{},
		Weights: WeightMap{},
		Learner: &Learner{Rate: 0.012, Decay: 1},
		Losser:  &LosserL2{},
	}

	n.LayerInput = LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			In: LogicInputImageInstruction{Depth: 1, Width: 28, Height: 28, Padding: 2},
		},
	})

	LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicConvolution{
			In: LogicConvolutionInstruction{
				Activator: &ActivatorSigmoid{},
				Filters:   8,
				Filter:    FilterInstruction{Width: 7, Height: 7, Stride: 2},
			},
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
			In: LogicConvolutionInstruction{
				Activator: &ActivatorSigmoid{},
				Filters:   6,
				Filter:    FilterInstruction{Width: 3, Height: 3, Stride: 1},
			},
		},
	})

	LayerNew(n, "Dense", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicDense{
			InActivator: &ActivatorSigmoid{},
			InLength:    20,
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

func (b *Builder04) Type() BuilderType {
	return BuilderType04
}
