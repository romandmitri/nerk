package class_v1_type

import "fmt"

type LayerListNewInstruction struct {
	Network *Network

	// InputFeatures is a LabelList for each Node (aka feature) in the input Layer.
	// In a 28x28 image there are 784 features.
	InputFeatures LabelList

	// HiddenNeurons is the number of neurons in each hidden layer.
	// This post says number of hidden neurons should be less than 2x of NumberInputFeatures value.
	// https://datascience.stackexchange.com/questions/28614/number-of-neurons-for-mnist-dataset-using-mlp
	HiddenNeurons   []int
	HiddenActivator Activator

	// OutputLabels is a LabelList for each Node in the output Layer.
	// There are 10 labels for 0,1,2...8,9 numbers.
	OutputLabels    LabelList
	OutputActivator Activator
}

func LayerListNew(in LayerListNewInstruction) LayerList {
	layerList := LayerList{}

	// Input.
	layerList.Append(LayerNew(LayerNewInstruction{
		Network:    in.Network,
		Type:       LayerTypeInput,
		Label:      "input",
		IsBias:     true,
		NodeLabels: in.InputFeatures,
		Activator:  &ActivatorOne{},
	}))

	// Hidden.
	for i, n := range in.HiddenNeurons {
		layerList.Append(LayerNew(LayerNewInstruction{
			Network:       in.Network,
			Type:          LayerTypeHidden,
			Label:         Label(fmt.Sprintf("hidden-%02d", i+1)),
			LayerPrevious: layerList.Last(),
			IsBias:        true,
			NodeLabels:    LabelListNew(n),
			Activator:     in.HiddenActivator,
		}))
	}

	// Output.
	layerList.Append(LayerNew(LayerNewInstruction{
		Network:       in.Network,
		Type:          LayerTypeOutput,
		Label:         "output",
		LayerPrevious: layerList.Last(),
		IsBias:        false,
		NodeLabels:    in.OutputLabels,
		Activator:     in.OutputActivator,
	}))

	// Truth.
	layerList.Append(LayerNew(LayerNewInstruction{
		Network:       in.Network,
		Type:          LayerTypeTruth,
		Label:         "truth",
		LayerPrevious: layerList.Last(),
		IsBias:        false,
		NodeLabels:    in.OutputLabels,
		Activator:     &ActivatorOne{},
	}))

	return layerList
}
