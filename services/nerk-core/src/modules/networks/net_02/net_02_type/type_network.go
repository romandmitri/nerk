package net_02_type

import (
	"nerk-core/src/common/utility/u_ctx"
)

type Network struct {
	Ctx u_ctx.Interface

	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	LayerInput  *Layer
	LayerOutput *Layer
	LayerTruth  *Layer
}

type NetworkInstruction struct {
	Ctx u_ctx.Interface
}

func NetworkNew(in NetworkInstruction) *Network {
	n := &Network{
		Ctx: in.Ctx,
	}

	layerInput := LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InStack: NodeMatrixStackInstruction{
				Depth:  1,
				Matrix: NodeMatrixInstruction{Width: 28, Height: 28, Padding: 2},
			},
		},
	})

	layerCon1 := LayerNew(n, "Convolution #1", LayerNewInstruction{
		Inputs: LayerList{layerInput},
		Logic:  &LogicConvolution{},
	})

	layerPool1 := LayerNew(n, "Pool #1", LayerNewInstruction{
		Inputs: LayerList{layerCon1},
		Logic:  &LogicPooling{},
	})

	layerCon2 := LayerNew(n, "Convolution #2", LayerNewInstruction{
		Inputs: LayerList{layerPool1},
		Logic:  &LogicConvolution{},
	})

	layerFlat1 := LayerNew(n, "Flatten #1", LayerNewInstruction{
		Inputs: LayerList{layerCon2},
		Logic:  &LogicFlatten{},
	})

	layerOutput := LayerNew(n, "Output", LayerNewInstruction{
		Inputs: LayerList{layerFlat1},
		Logic:  &LogicSoftmax{},
	})

	layerTruth := LayerNew(n, "Truth", LayerNewInstruction{
		Inputs: LayerList{layerOutput},
		Logic: &LogicTruth{
			InLabels: LabelListNew(0, 9),
		},
	})

	n.LayerInput = layerInput
	n.LayerOutput = layerOutput
	n.LayerTruth = layerTruth

	return n
}

func (n *Network) ApplyInstance(in *Instance) {
	// TODO: reidenzon - Finish me!
	// TODO: reidenzon - Track results!
}

func (n *Network) Diagram() string {

	//mapInputOutput := make(map[u_puml.Id]u_puml.Id)

	out := ""

	layerList := n.GetLayers()

	out += layerList.GetPumlLayers()
	out += layerList.GetPumlConnections()

	return out
}

func (n *Network) GetLayers() LayerList {
	return n.LayerInput.GetLayers()
}
