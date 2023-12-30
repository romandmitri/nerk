package cifar10_v1

import (
	"nerk-core/src/modules/networks/class_v2"
)

const BuilderType01 class_v2.BuilderType = "builder-01"

type Builder01 struct {
}

func (b *Builder01) Build(in class_v2.BuilderInstruction) *class_v2.Network {

	// Results
	// #1 Test: 35%

	n := class_v2.NetworkNew(in.Ctx, b)

	n.LayerInput = class_v2.LayerNew(n, "Input", class_v2.LayerNewInstruction{
		Logic: &class_v2.LogicInputImage{
			In: class_v2.LogicInputImageInstruction{Depth: 3, Width: 32, Height: 32, Padding: 0},
		},
	})

	class_v2.LayerNew(n, "Dense #1", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicDense{
			InActivator: &class_v2.ActivatorSigmoid{},
			InLength:    20,
		},
	})

	class_v2.LayerNew(n, "Dense #2", class_v2.LayerNewInstruction{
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

func (b *Builder01) Type() class_v2.BuilderType {
	return BuilderType01
}
