package network

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
)

type LayerList []*Layer

type LayerListNewInstruction struct {

	// InputFeatures is a LabelList for each Node (aka feature) in the input Layer.
	// In a 28x28 image there are 784 features.
	InputFeatures LabelList

	// NumberHiddenNeurons is the number of neurons in each hidden layer.
	// This post says number of hidden neurons should be less than 2x of NumberInputFeatures value.
	// https://datascience.stackexchange.com/questions/28614/number-of-neurons-for-mnist-dataset-using-mlp
	NumberHiddenNeurons []int

	// OutputLabels is a LabelList for each Node in the output Layer.
	// There are 10 labels for 0,1,2...8,9 numbers.
	OutputLabels LabelList
}

func LayerListNew(in LayerListNewInstruction) LayerList {
	layerList := LayerList{}

	// Input.
	layerList.Append(LayerNew(LayerNewInstruction{
		Label:      "input",
		NodeLabels: in.InputFeatures,
	}))

	// Hidden.
	for i, n := range in.NumberHiddenNeurons {
		layerList.Append(LayerNew(LayerNewInstruction{
			Label:         Label(fmt.Sprintf("hidden-%02d", i+1)),
			NodeLabels:    LabelListNew(n),
			PreviousLayer: layerList.Last(),
		}))
	}

	// Output.
	layerList.Append(LayerNew(LayerNewInstruction{
		Label: "output",
		// TODO: reidenzon - Consider this?!
		//IsBias: false,
		NodeLabels:    in.OutputLabels,
		PreviousLayer: layerList.Last(),
	}))

	return layerList
}

func (ll *LayerList) Append(in *Layer) {
	*ll = append(*ll, in)
}

func (ll LayerList) Apply(in *Instance) {
	ll.GetLayerInput().Apply(in)
	for _, layer := range ll[1:] {
		layer.Compute()
	}
}

func (ll LayerList) CliPrint() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Layers...")
	ll.GetLayerInput().CliPrintInput()
	for _, layer := range ll.GetLayerHiddenList() {
		layer.CliPrint()
	}
	ll.GetLayerOutput().CliPrint()
	u_cli.PrintLn("")
	u_cli.PrintLn("")
}

func (ll LayerList) GetLayerInput() *Layer {
	return ll[0]
}

func (ll LayerList) GetLayerHiddenList() LayerList {
	layerList := LayerList{}
	for i := 1; i < len(ll)-1; i++ {
		layerList.Append(ll[i])
	}
	return layerList
}

func (ll LayerList) GetLayerOutput() *Layer {
	return ll.Last()
}

func (ll LayerList) Last() *Layer {
	length := len(ll)
	if length == 0 {
		return nil
	}
	return ll[length-1]
}
