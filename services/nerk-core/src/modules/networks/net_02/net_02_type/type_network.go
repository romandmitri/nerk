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

	Result *NetworkResult
}

type NetworkInstruction struct {
	Ctx u_ctx.Interface
}

func NetworkNew(in NetworkInstruction) *Network {
	// TODO: reidenzon - Initial weights borrowed from here to confirm maths.
	// https://docs.google.com/spreadsheets/d/135jBBOzy2bSql9YZoVdanD9x7pj_zUnjPOXRQOQrCJU/edit#gid=0

	b := &Builder01{}
	//b := &Builder02{}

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

func (n *Network) ResultReset() {
	n.Result = NetworkResultNew()
}
