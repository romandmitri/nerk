package mnist_02

import "nerk-core/src/common/utility/u_guid"

const BuilderType03 BuilderType = "builder-03"

type Builder03 struct{}

func (b *Builder03) Build(in NetworkInstruction) *Network {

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
			In: LogicInputImageInstruction{Depth: 1, Width: 28, Height: 28, Padding: 2},
		},
	})

	LayerNew(n, "Convolution", LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &LogicConvolution{
			In: LogicConvolutionInstruction{
				Activator: &ActivatorRelu{},
				Filters:   2,
				Filter:    FilterInstruction{Width: 3, Height: 3, Stride: 1},
			},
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

func (b *Builder03) Type() BuilderType {
	return BuilderType03
}
