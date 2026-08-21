package mnist_v3

import (
	"nerk-core/src/modules/networks/class_v2"
)

const BuilderType02 class_v2.BuilderType = "builder-02"

type Builder02 struct{}

func (b *Builder02) Build(in class_v2.BuilderInstruction) *class_v2.Network {

	// Results
	// #1 Test: xx%

	n := class_v2.NetworkNew(in.Ctx, b)
	n.Learner = &class_v2.Learner{Rate: 0.05, Decay: 1}

	n.LayerInput = class_v2.LayerNew(n, "Input", class_v2.LayerNewInstruction{
		Logic: &class_v2.LogicInputImage{
			In: class_v2.LogicInputImageInstruction{Depth: 1, Width: 28, Height: 28, Padding: 0},
		},
	})

	class_v2.LayerNew(n, "Encoder", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorSigmoid{},
				Filters:   8,
				Filter:    class_v2.FilterInstruction{Width: 7, Height: 7, Stride: 2},
			},
		},
	})

	//class_v2.LayerNew(n, "Encoder", class_v2.LayerNewInstruction{
	//	Inputs: n.LayersLast(),
	//	Logic: &class_v2.LogicPoolMax{
	//		InFilter: class_v2.FilterInstructionNew(2),
	//	},
	//})

	class_v2.LayerNew(n, "Encoder", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorSigmoid{},
				Filters:   6,
				Filter:    class_v2.FilterInstruction{Width: 3, Height: 3, Stride: 1},
			},
		},
	})

	class_v2.LayerNew(n, "Encoder", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSigmoid{},
			InLength:    80,
		},
	})

	class_v2.LayerNew(n, "Bottleneck", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSigmoid{},
			InLength:    32,
		},
	})

	class_v2.LayerNew(n, "Decoder", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSigmoid{},
			InLength:    80,
		},
	})

	class_v2.LayerNew(n, "Decoder", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSigmoid{},
			InLength:    28 * 28,
		},
	})

	n.LayerTruth = class_v2.LayerNew(n, "Truth (Image)", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicTruthImage{
			In: class_v2.LogicTruthImageInstruction{Depth: 1, Width: 28, Height: 28},
		},
	})

	return n
}

func (b *Builder02) Type() class_v2.BuilderType {
	return BuilderType02
}
