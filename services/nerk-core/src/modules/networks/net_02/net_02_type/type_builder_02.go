package net_02_type

import "nerk-core/src/common/utility/u_guid"

type Builder02 struct{}

func (b *Builder02) Build(in NetworkInstruction) *Network {
	// TODO: reidenzon - Initial weights borrowed from here to confirm maths.
	// https://docs.google.com/spreadsheets/d/135jBBOzy2bSql9YZoVdanD9x7pj_zUnjPOXRQOQrCJU/edit#gid=0

	n := &Network{
		Ctx:    in.Ctx,
		Guid:   u_guid.NewShort(),
		Losser: &LosserL2{},
	}

	layerInput := LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InDepth: 1, InWidth: 28, InHeight: 28, InPadding: 1,
		},
	})

	layer10 := LayerNew(n, "Convolution #1", LayerNewInstruction{
		Inputs: LayerList{layerInput},
		Logic: &LogicConvolution{
			InFilters: 4,
			InFilter:  FilterInstruction{Width: 3, Height: 3, Stride: 1},
		},
	})

	layer20 := LayerNew(n, "Convolution #2", LayerNewInstruction{
		Inputs: LayerList{layer10},
		Logic: &LogicConvolution{
			InFilters: 4,
			InFilter:  FilterInstruction{Width: 3, Height: 3, Stride: 1},
		},
	})

	layer30 := LayerNew(n, "Pooling (Max)", LayerNewInstruction{
		Inputs: LayerList{layer20},
		Logic: &LogicPooling{
			//InFilter: FilterInstruction{Width: 2, Height: 2, Stride: 2},
			InFilter: FilterInstruction{Width: 4, Height: 4, Stride: 4},
		},
	})

	layer40 := LayerNew(n, "Dense #1", LayerNewInstruction{
		Inputs: LayerList{layer30},
		Logic: &LogicDense{
			InActivator: &ActivatorEmpty{},
			//InActivator: &ActivatorRelu{},
			InLength: 8,
		},
	})

	layer50 := LayerNew(n, "Dense #2", LayerNewInstruction{
		Inputs: LayerList{layer40},
		Logic: &LogicDense{
			InActivator: &ActivatorSoftmax{},
			InLength:    10,
		},
	})

	labels := LabelListNew(0, 9)

	layerOutput := LayerNew(n, "Output", LayerNewInstruction{
		Inputs: LayerList{layer50},
		Logic: &LogicOutput{
			InLabels: labels,
		},
	})

	layerTruth := LayerNew(n, "Truth", LayerNewInstruction{
		Inputs: LayerList{layerOutput},
		Logic: &LogicTruth{
			InLabels: labels,
		},
	})

	n.LayerInput = layerInput
	n.LayerOutput = layerOutput
	n.LayerTruth = layerTruth

	return n
}
