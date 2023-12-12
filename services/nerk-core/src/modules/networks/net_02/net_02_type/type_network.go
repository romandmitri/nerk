package net_02_type

import (
	"fmt"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_guid"
)

type Network struct {
	Ctx u_ctx.Interface

	Guid u_guid.GUID

	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	LayerInput  *Layer
	LayerOutput *Layer
	LayerTruth  *Layer

	Losser Losser
}

type NetworkInstruction struct {
	Ctx u_ctx.Interface
}

func NetworkNew(in NetworkInstruction) *Network {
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
			InActivator: &ActivatorEmpty{},
			InLength:    10,
		},
	})

	layer60 := LayerNew(n, "Softmax", LayerNewInstruction{
		Inputs: LayerList{layer50},
		Logic:  &LogicSoftmax{},
	})

	labels := LabelListNew(0, 9)

	layerOutput := LayerNew(n, "Output", LayerNewInstruction{
		Inputs: LayerList{layer60},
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

func (n *Network) ApplyInstance(in *Instance) {
	n.LayerInput.ApplyInstance(in)
	in.Result = InstanceResultNew(n)
}

func (n *Network) BackPropagate(in *Instance) {
	n.LayerTruth.BackPropagate(in)
}

func (n *Network) GetLayers() LayerList {
	return n.LayerInput.GetLayers()
}

func (n *Network) Print() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Network...")

	u_cli.PrintLn("")
	u_cli.PrintLn("Layers...")
	n.LayerInput.Print()
}

func (n *Network) PumlId() u_puml.Id {
	return u_puml.IdNew(n.Guid.String())
}

func (n *Network) PumlDiagram() string {

	out := ""

	layerList := n.GetLayers()

	out += layerList.GetPumlLayers()
	out += layerList.GetPumlConnections()

	out += n.PumlNetwork(layerList)

	return out
}

func (n *Network) PumlNetwork(layerList LayerList) string {
	return fmt.Sprintf(`
rectangle %s [
**Network**
==
layers: %s
weights: %s
edges: %s
]
%s ..> %s
`,
		n.PumlId(),
		Shape(fmt.Sprintf("%d", layerList.Length())).Puml(),
		layerList.WeightCounter().Shape().Puml(),
		layerList.EdgeCounter().Shape().Puml(),
		n.PumlId(),
		n.LayerInput.PumlId(),
	)
}
