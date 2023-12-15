package net_02

import (
	"fmt"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_guid"
)

type Network struct {
	Ctx u_ctx.Interface

	Guid    u_guid.GUID
	Builder Builder

	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	LayerInput *Layer
	LayerTruth *Layer

	Learner *Learner
	Losser  Losser

	Result *NetworkResult
}

type NetworkInstruction struct {
	Ctx u_ctx.Interface
}

func NetworkNew(in NetworkInstruction) *Network {
	b := &Builder05{}
	n := b.Build(in)
	return n
}

func (n *Network) ApplyInstance(in *Instance) {
	n.LayerInput.ApplyInstance(in)
	in.Result = InstanceResultNew(n)
}

func (n *Network) BackPropagate(in *Instance) {
	n.LayerTruth.BackPropagate(in)
}

func (n *Network) Export() *[]byte {
	ne := &ExportNetwork{
		Version: config.V.AppVersion,
		Builder: n.Builder.Export(),
		Layers:  n.Layers().Export(),
	}
	return ne.Encode()
}

func (n *Network) Layers() LayerList {
	list := LayerList{}
	n.LayerInput.GetLayers(&list)
	return list
}

func (n *Network) LayersLast() LayerList {
	return LayerList{n.Layers().Last()}
}

func (n *Network) Print() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Network...")

	u_cli.PrintLn("")
	u_cli.PrintLn("Layers...")

	for _, layer := range n.Layers() {
		layer.Print()
	}
}

func (n *Network) PumlId() u_puml.Id {
	return u_puml.IdNew(n.Guid.String())
}

func (n *Network) PumlDiagram() string {

	out := ""

	layerList := n.Layers()

	out += layerList.PumpLayers()
	out += layerList.PumlConnections()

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

func (n *Network) ResultReset() {
	n.Result = NetworkResultNew()
}
