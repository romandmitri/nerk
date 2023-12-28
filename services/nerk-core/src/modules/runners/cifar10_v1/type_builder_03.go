package cifar10_v1

import (
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/modules/networks/class_v2"
)

const BuilderType03 class_v2.BuilderType = "builder-03"

type Builder03 struct {
}

func (b *Builder03) Build(in class_v2.BuilderInstruction) *class_v2.Network {

	// Results
	// #1 Test: xx%

	n := &class_v2.Network{
		Ctx:               in.Ctx,
		Guid:              u_guid.NewShort(),
		Builder:           b,
		InstanceListTrain: class_v2.InstanceList{},
		InstanceListTest:  class_v2.InstanceList{},
		Nodes:             class_v2.NodeMap{},
		Weights:           class_v2.WeightMap{},
		Learner:           &class_v2.Learner{Rate: 0.02, Decay: .98},
		Losser:            &class_v2.LosserL2{},
	}

	n.LayerInput = class_v2.LayerNew(n, "Input", class_v2.LayerNewInstruction{
		Logic: &class_v2.LogicInputImage{
			In: class_v2.LogicInputImageInstruction{Depth: 3, Width: 32, Height: 32, Padding: 0},
		},
	})

	class_v2.LayerNew(n, "Convolution", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorRelu{},
				Filters:   6,
				Filter:    class_v2.FilterInstruction{Width: 3, Height: 3, Stride: 1},
			},
		},
	})

	class_v2.LayerNew(n, "Pool", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicPoolMax{
			InFilter: class_v2.FilterInstructionNew(2),
		},
	})

	class_v2.LayerNew(n, "Convolution", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorRelu{},
				Filters:   16,
				Filter:    class_v2.FilterInstruction{Width: 3, Height: 3, Stride: 1},
			},
		},
	})

	class_v2.LayerNew(n, "Pool", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicPoolMax{
			InFilter: class_v2.FilterInstructionNew(2),
		},
	})

	class_v2.LayerNew(n, "Convolution", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicConvolution{
			In: class_v2.LogicConvolutionInstruction{
				Activator: &class_v2.ActivatorRelu{},
				Filters:   32,
				Filter:    class_v2.FilterInstruction{Width: 3, Height: 3, Stride: 1},
			},
		},
	})

	class_v2.LayerNew(n, "Pool", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic:  &class_v2.LogicPoolGlobalAverage{},
	})

	//class_v2.LayerNew(n, "Dense", class_v2.LayerNewInstruction{
	//	Inputs: n.LayersLast(),
	//	Logic: &class_v2.LogicDense{
	//		InActivator: &class_v2.ActivatorSigmoid{},
	//		InLength:    20,
	//	},
	//})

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
			InLabels: in.Labels,
		},
	})

	return n
}

func (b *Builder03) Type() class_v2.BuilderType {
	return BuilderType03
}
