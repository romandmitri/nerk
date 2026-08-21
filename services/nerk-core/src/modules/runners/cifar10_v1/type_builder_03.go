package cifar10_v1

import (
	"nerk-core/src/modules/networks/class_v2"
)

const BuilderType03 class_v2.BuilderType = "builder-03"

type Builder03 struct {
}

func (b *Builder03) Build(in class_v2.BuilderInstruction) *class_v2.Network {

	// Results
	// #1 Test: xx%

	n := class_v2.NetworkNew(in.Ctx, b)
	n.Learner = &class_v2.Learner{Rate: 0.05, Decay: .98}

	n.LayerInput = class_v2.LayerNew(n, "Input", class_v2.LayerNewInstruction{
		Logic: &class_v2.LogicInputImage{
			In: class_v2.LogicInputImageInstruction{Depth: 3, Width: 32, Height: 32, Padding: 0},
		},
	})

	class_v2.LayerNew(n, "Convolution", class_v2.LayerNewInstruction{
		Inputs:   n.LayersLast(),
		IsThread: true,
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorSigmoid{},
				Filters:   32,
				Filter:    class_v2.FilterInstruction{Width: 5, Height: 5, Stride: 2},
			},
		},
	})

	//class_v2.LayerNew(n, "Pool (Max)", class_v2.LayerNewInstruction{
	//	Inputs: n.LayersLast(),
	//	Logic: &class_v2.LogicPoolMax{
	//		InFilter: class_v2.FilterInstructionNew(2),
	//	},
	//})

	class_v2.LayerNew(n, "Convolution", class_v2.LayerNewInstruction{
		Inputs:   n.LayersLast(),
		IsThread: true,
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorSigmoid{},
				Filters:   64,
				Filter:    class_v2.FilterInstruction{Width: 5, Height: 5, Stride: 2},
			},
		},
	})

	//class_v2.LayerNew(n, "Pool (Max)", class_v2.LayerNewInstruction{
	//	Inputs: n.LayersLast(),
	//	Logic: &class_v2.LogicPoolMax{
	//		InFilter: class_v2.FilterInstructionNew(2),
	//	},
	//})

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

	n.LayerTruth = class_v2.LayerNew(n, "Truth (Label)", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicTruthLabel{
			InLabels: in.Labels,
		},
	})

	return n
}

func (b *Builder03) Type() class_v2.BuilderType {
	return BuilderType03
}
