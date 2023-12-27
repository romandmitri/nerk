package mnist_02

import "nerk-core/src/common/utility/u_guid"

const BuilderType05 BuilderType = "builder-05"

type Builder05 struct{}

func (b *Builder05) Build(in NetworkInstruction) *Network {

	// Results
	// #1 Test: __%

	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Nodes:   NodeMap{},
		Weights: WeightMap{},
		Learner: &Learner{Rate: 0.02, Decay: 0.98},
		Losser:  &LosserL2{},
	}

	n.LayerInput = LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			In: LogicInputImageInstruction{Depth: 1, Width: 28, Height: 28, Padding: 0},
		},
	})

	in21 := LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: LayerList{n.LayerInput},
		Logic: &LogicConvolution{
			In: LogicConvolutionInstruction{
				Activator: &ActivatorSigmoid{},
				Filters:   8,
				Filter:    FilterInstruction{Width: 7, Height: 7, Stride: 2},
			},
		},
	})

	LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: LayerList{n.LayerInput, in21},
		Logic: &LogicConvolution{
			In: LogicConvolutionInstruction{
				Activator: &ActivatorSigmoid{},
				Filters:   8,
				Filter:    FilterInstruction{Width: 5, Height: 5, Stride: 2},
			},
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

func (b *Builder05) Type() BuilderType {
	return BuilderType05
}
