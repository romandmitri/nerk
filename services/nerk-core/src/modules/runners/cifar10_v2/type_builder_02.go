package cifar10_v2

import (
	"nerk-core/src/modules/networks/class_v2"
)

const BuilderType02 class_v2.BuilderType = "builder-02"

type Builder02 struct {
}

func (b *Builder02) Build(in class_v2.BuilderInstruction) *class_v2.Network {

	// Results
	// #1 Test: 35%

	n := class_v2.NetworkNew(in.Ctx, b)
	n.Learner = &class_v2.Learner{Rate: 0.05}

	n.LayerInput = class_v2.LayerNew(n, "Input", class_v2.LayerNewInstruction{
		Logic: &class_v2.LogicInputImage{
			In: class_v2.LogicInputImageInstruction{Depth: 3, Width: 32, Height: 32},
		},
	})

	class_v2.LayerNew(n, "Encoder", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorSigmoid{},
				Filters:   16,
				Filter:    class_v2.FilterInstruction{Width: 5, Height: 5, Stride: 2},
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
				Filters:   16,
				Filter:    class_v2.FilterInstruction{Width: 5, Height: 5, Stride: 2},
			},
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
			InLength:    320,
		},
	})

	class_v2.LayerNew(n, "Decoder", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSigmoid{},
			InLength:    3 * 32 * 32,
		},
	})

	n.LayerTruth = class_v2.LayerNew(n, "Truth (Image)", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicTruthImage{
			In: class_v2.LogicTruthImageInstruction{Depth: 3, Width: 32, Height: 32},
		},
	})

	return n
}

func (b *Builder02) Type() class_v2.BuilderType {
	return BuilderType02
}
