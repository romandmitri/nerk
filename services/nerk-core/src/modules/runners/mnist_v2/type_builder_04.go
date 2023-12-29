package mnist_v2

import (
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/modules/networks/class_v2"
)

const BuilderType04 class_v2.BuilderType = "builder-04"

type Builder04 struct{}

func (b *Builder04) Build(in class_v2.BuilderInstruction) *class_v2.Network {

	// Results
	// #1 Test: 97.88%
	// #2 Test: 98.02%

	n := &class_v2.Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Nodes:   class_v2.NodeMap{},
		Weights: class_v2.WeightMap{},
		Learner: &class_v2.Learner{Rate: 0.012, Decay: .98},
		Losser:  &class_v2.LosserL2{},
	}

	n.LayerInput = class_v2.LayerNew(n, "Input", class_v2.LayerNewInstruction{
		Logic: &class_v2.LogicInputImage{
			In: class_v2.LogicInputImageInstruction{Depth: 1, Width: 28, Height: 28, Padding: 2},
		},
	})

	class_v2.LayerNew(n, "Convolution", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorSigmoid{},
				Filters:   8,
				Filter:    class_v2.FilterInstruction{Width: 7, Height: 7, Stride: 2},
			},
		},
	})

	class_v2.LayerNew(n, "Pool (Max)", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicPoolMax{
			InFilter: class_v2.FilterInstructionNew(2),
		},
	})

	class_v2.LayerNew(n, "Convolution", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorSigmoid{},
				Filters:   6,
				Filter:    class_v2.FilterInstruction{Width: 3, Height: 3, Stride: 1},
			},
		},
	})

	class_v2.LayerNew(n, "Dense", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSigmoid{},
			InLength:    20,
		},
	})

	class_v2.LayerNew(n, "Dense", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSoftmax{},
			InLength:    10,
		},
	})

	n.LayerTruth = class_v2.LayerNew(n, "Truth", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicTruth{
			InLabels: class_v2.LabelListNew(0, 9),
		},
	})

	return n
}

func (b *Builder04) Type() class_v2.BuilderType {
	return BuilderType04
}
