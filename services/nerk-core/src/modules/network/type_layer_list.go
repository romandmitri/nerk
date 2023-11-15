package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/modules/network/network_activator"
)

// Deprecated: TODO: reidenzon - Refactor into LayerCollection instead?!
type LayerList []*Layer

type LayerListNewInstruction struct {

	// InputFeatures is a LabelList for each Node (aka feature) in the input Layer.
	// In a 28x28 image there are 784 features.
	InputFeatures LabelList

	// HiddenNeurons is the number of neurons in each hidden layer.
	// This post says number of hidden neurons should be less than 2x of NumberInputFeatures value.
	// https://datascience.stackexchange.com/questions/28614/number-of-neurons-for-mnist-dataset-using-mlp
	HiddenNeurons   []int
	HiddenActivator network_activator.Activator

	// OutputLabels is a LabelList for each Node in the output Layer.
	// There are 10 labels for 0,1,2...8,9 numbers.
	OutputLabels    LabelList
	OutputActivator network_activator.Activator
}

func LayerListNew(in LayerListNewInstruction) LayerList {
	layerList := LayerList{}

	// Input.
	layerList.Append(LayerNew(LayerNewInstruction{
		Type:       LayerTypeInput,
		Label:      "input",
		IsBias:     true,
		NodeLabels: in.InputFeatures,
	}))

	// Hidden.
	for i, n := range in.HiddenNeurons {
		layerList.Append(LayerNew(LayerNewInstruction{
			Type:          LayerTypeHidden,
			Label:         Label(fmt.Sprintf("hidden-%02d", i+1)),
			IsBias:        true,
			PreviousLayer: layerList.Last(),
			NodeLabels:    LabelListNew(n),
			Activator:     in.HiddenActivator,
		}))
	}

	// Output.
	layerList.Append(LayerNew(LayerNewInstruction{
		Type:          LayerTypeOutput,
		Label:         "output",
		PreviousLayer: layerList.Last(),
		NodeLabels:    in.OutputLabels,
		Activator:     in.OutputActivator,
	}))

	// Truth.
	layerList.Append(LayerNew(LayerNewInstruction{
		Type:          LayerTypeTruth,
		Label:         "truth",
		PreviousLayer: layerList.Last(),
		NodeLabels:    in.OutputLabels,
	}))

	return layerList
}

func (ll *LayerList) Append(in *Layer) {
	*ll = append(*ll, in)
}

func (ll LayerList) ApplyInstance(in *Instance) {
	ll.GetLayer(LayerTypeInput).ApplyValues(in.Features)
	ll.GetLayer(LayerTypeTruth).ApplyValues(in.Truths)
	for _, layer := range ll {
		if LayerTypeListCompute.IsHas(layer.Type) {
			layer.Compute()
		}
	}
}

func (ll LayerList) CliPrint() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Layers...")
	ll.GetLayer(LayerTypeInput).CliPrintInput()
	for _, layer := range ll {
		if layer.Type == LayerTypeHidden {
			layer.CliPrint()
		}
	}
	ll.GetLayer(LayerTypeOutput).CliPrint()
	ll.GetLayer(LayerTypeTruth).CliPrintTruth()
	u_cli.PrintLn("")
	u_cli.PrintLn("")
}
func (ll LayerList) GetLayer(t LayerType) *Layer {
	for _, l := range ll {
		if l.Type == t {
			return l
		}
	}
	return nil
}

func (ll LayerList) Last() *Layer {
	length := len(ll)
	if length == 0 {
		return nil
	}
	return ll[length-1]
}
