package net_02_type

import (
	"nerk-core/src/common/utility/u_cli"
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
	// TODO: reidenzon - Initial weights borrowed from here to confirm maths.
	// https://docs.google.com/spreadsheets/d/135jBBOzy2bSql9YZoVdanD9x7pj_zUnjPOXRQOQrCJU/edit#gid=0

	n := &Network{
		Ctx: in.Ctx,
	}

	layerInput := LayerNew(n, "Input", LayerNewInstruction{
		Logic: &LogicInputImage{
			InDepth: 1, InWidth: 28, InHeight: 28, InPadding: 1,
		},
	})

	layer10 := LayerNew(n, "Convolution #1", LayerNewInstruction{
		Inputs: LayerList{layerInput},
		Logic: &LogicConvolution{
			InFilters: 3,
			InFilter:  FilterInstruction{Width: 3, Height: 3, Stride: 1},
			// TODO: reidenzon - Debug only!
			Filters: FilterList{
				&Filter{Bias: Weight(0.1299).Pointer(), Weights: WeightMatrixStack{WeightMatrix{
					WeightVectorFromFloats(0.2441, 0.1687, 0.1256),
					WeightVectorFromFloats(0.1984, -0.1769, -0.419),
					WeightVectorFromFloats(0.2324, 0.4896, 0.2537),
				}}},
				&Filter{Bias: Weight(0.0934).Pointer(), Weights: WeightMatrixStack{WeightMatrix{
					WeightVectorFromFloats(-0.0527, 0.4222, -0.1217),
					WeightVectorFromFloats(0.3395, 0.3851, -0.1554),
					WeightVectorFromFloats(-0.4949, -0.5387, 0.0277),
				}}},
				&Filter{Bias: Weight(0.0912).Pointer(), Weights: WeightMatrixStack{WeightMatrix{
					WeightVectorFromFloats(-0.4183, -0.0868, 0.6024),
					WeightVectorFromFloats(-0.4019, 0.0847, 0.1935),
					WeightVectorFromFloats(-0.0483, -0.2077, 0.5169),
				}}},
			},
		},
	})

	layer20 := LayerNew(n, "Convolution #2", LayerNewInstruction{
		Inputs: LayerList{layer10},
		Logic: &LogicConvolution{
			InFilters: 3,
			InFilter:  FilterInstruction{Width: 3, Height: 3, Stride: 1},
			// TODO: reidenzon - Debug only!
			Filters: FilterList{
				&Filter{Bias: Weight(0.1177).Pointer(), Weights: WeightMatrixStack{
					WeightMatrix{
						WeightVectorFromFloats(0.11, 0.54, 0.15),
						WeightVectorFromFloats(-0.13, 0.19, 0.23),
						WeightVectorFromFloats(0.11, -0.11, -0.24),
					},
					WeightMatrix{
						WeightVectorFromFloats(-0.05, 0.00, -0.43),
						WeightVectorFromFloats(-0.18, 0.06, -0.08),
						WeightVectorFromFloats(0.46, 0.02, 0.14),
					},
					WeightMatrix{
						WeightVectorFromFloats(0.08, -0.07, 0.09),
						WeightVectorFromFloats(0.27, -0.18, 0.35),
						WeightVectorFromFloats(-0.20, -0.15, 0.10),
					},
				}},
				&Filter{Bias: Weight(0.0693).Pointer(), Weights: WeightMatrixStack{
					WeightMatrix{
						WeightVectorFromFloats(0.00, -0.11, -0.10),
						WeightVectorFromFloats(-0.16, -0.31, -0.16),
						WeightVectorFromFloats(-0.18, -0.15, -0.15),
					},
					WeightMatrix{
						WeightVectorFromFloats(0.00, 0.22, -0.07),
						WeightVectorFromFloats(-0.04, 0.08, -0.07),
						WeightVectorFromFloats(0.02, -0.14, -0.42),
					},
					WeightMatrix{
						WeightVectorFromFloats(0.31, -0.02, 0.40),
						WeightVectorFromFloats(0.39, 0.39, 0.23),
						WeightVectorFromFloats(-0.11, 0.19, 0.49),
					},
				}},
				&Filter{Bias: Weight(0.1182).Pointer(), Weights: WeightMatrixStack{
					WeightMatrix{
						WeightVectorFromFloats(-0.17, -0.10, 0.39),
						WeightVectorFromFloats(0.41, -0.13, 0.32),
						WeightVectorFromFloats(0.19, 0.20, 0.23),
					},
					WeightMatrix{
						WeightVectorFromFloats(0.09, -0.11, 0.41),
						WeightVectorFromFloats(0.10, 0.36, -0.14),
						WeightVectorFromFloats(0.15, 0.44, 0.42),
					},
					WeightMatrix{
						WeightVectorFromFloats(0.01, 0.22, -0.22),
						WeightVectorFromFloats(-0.25, -0.27, -0.21),
						WeightVectorFromFloats(-0.41, -0.29, -0.32),
					},
				}},
			},
		},
	})

	layer30 := LayerNew(n, "Pooling (Max)", LayerNewInstruction{
		Inputs: LayerList{layer20},
		Logic: &LogicPooling{
			InFilter: FilterInstruction{Width: 2, Height: 2, Stride: 2},
		},
	})

	layerOutput := LayerNew(n, "Output", LayerNewInstruction{
		Inputs: LayerList{layer30},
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
	n.LayerInput.ApplyInstance(in)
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

func (n *Network) Print() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Network...")

	u_cli.PrintLn("")
	u_cli.PrintLn("Layers...")
	n.LayerInput.Print()
}
