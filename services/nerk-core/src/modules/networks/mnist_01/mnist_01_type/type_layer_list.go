package mnist_01_type

import (
	"nerk-core/src/common/utility/u_cli"
)

// Deprecated: TODO: reidenzon - Refactor into LayerCollection instead?!
type LayerList []*Layer

func (ll *LayerList) Append(in *Layer) {
	*ll = append(*ll, in)
}

func (ll LayerList) ApplyInstance(in *Instance) {
	ll.GetLayer(LayerTypeInput).ApplyValues(in.Features)
	ll.GetLayer(LayerTypeTruth).ApplyValues(in.Truths)
	for _, layer := range ll {
		if LayerTypeListCompute.IsHas(layer.Type) {
			layer.ComputeValues()
		}
	}
}

func (ll LayerList) CliPrint() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Layers...")
	ll.GetLayer(LayerTypeInput).CliPrintInput()
	for _, layer := range ll {
		if layer.Type == LayerTypeHidden {
			layer.CliPrintHidden()
		}
	}
	ll.GetLayer(LayerTypeOutput).CliPrintOutput()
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
