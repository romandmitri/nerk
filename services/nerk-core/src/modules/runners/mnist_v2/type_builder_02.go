package mnist_v2

import (
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/modules/networks/class_v2"
)

const BuilderType02 class_v2.BuilderType = "builder-02"

type Builder02 struct{}

func (b *Builder02) Build(in class_v2.BuilderInstruction) *class_v2.Network {

	// Results
	// #1 Test: 94.63%

	n := &class_v2.Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Nodes:   class_v2.NodeMap{},
		Weights: class_v2.WeightMap{},
		Learner: &class_v2.Learner{Rate: 0.01, Decay: 1},
		Losser:  &class_v2.LosserL2{},
	}

	n.LayerInput = class_v2.LayerNew(n, "Input", class_v2.LayerNewInstruction{
		Logic: &class_v2.LogicInputImage{
			In: class_v2.LogicInputImageInstruction{Depth: 1, Width: 28, Height: 28, Padding: 0},
		},
	})

	class_v2.LayerNew(n, "Pool (Max)", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicPoolMax{
			InFilter: class_v2.FilterInstructionNew(2),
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

	n.LayerTruth = class_v2.LayerNew(n, "Truth", class_v2.LayerNewInstruction{
		Inputs: n.LayersLast(),
		Logic: &class_v2.LogicTruth{
			InLabels: class_v2.LabelListNew(0, 9),
		},
	})

	return n
}

func (b *Builder02) Type() class_v2.BuilderType {
	return BuilderType02
}
