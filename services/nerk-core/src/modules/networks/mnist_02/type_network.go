package mnist_02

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

	Nodes   NodeMap
	Weights WeightMap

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
	//b := &Builder01{}
	//b := &Builder02{}
	//b := &Builder03{}
	//b := &Builder04{}
	//b := &Builder05{}
	b := &BuilderImport{Path: "2023/12/20231226-2155-0639-6122-31306b2c5fd6-0.980200.json"}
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
		Learner: n.Learner.Export(),
		Builder: n.Builder.Type(),
		Result:  n.Result.Export(),
		Weights: n.Weights.Export(),
		Layers:  n.Layers().Export(),
	}
	return ne.Encode()
}

func (n *Network) Layers() LayerList {
	list := LayerList{}
	n.LayerInput.GetLayers(&list)
	return list
}

func (n *Network) LayersByGuidList(inList u_guid.GUIDList) LayerList {
	list := LayerList{}
	for _, layer := range n.Layers() {
		if inList.IsHas(layer.Guid) {
			list.Append(layer)
		}
	}
	return list
}

func (n *Network) LayersLast() LayerList {
	return LayerList{n.Layers().Last()}
}

func (n *Network) Print() {
	layerList := n.Layers()

	u_cli.PrintLn("")
	u_cli.PrintLn("Network...")
	u_cli.PrintLn(fmt.Sprintf("↳ Builder... [%s]", n.Builder.Type().Cli()))
	u_cli.PrintLn(fmt.Sprintf("↳ Weights... [%s]", n.Weights.Shape().Cli()))
	u_cli.PrintLn(fmt.Sprintf("↳ Edges... [%s]", layerList.EdgeMap().Shape().Cli()))

	layerList.Print()
}

func (n *Network) PumlId() u_puml.Id {
	return u_puml.IdNew(n.Guid.String())
}

func (n *Network) PumlDiagram() string {

	out := ""

	layerList := n.Layers()

	out += layerList.PumpLayers()
	out += layerList.PumlConnections()

	out += n.PumlNetwork()

	return out
}

func (n *Network) PumlNetwork() string {
	layerList := n.Layers()
	return fmt.Sprintf(`
rectangle %s [
**Network**
==
builder: %s
nodes: %s
layers: %s
weights: %s
edges: %s
]
%s ..> %s
`,
		n.PumlId(),
		n.Builder.Type().Puml(),
		n.Nodes.Shape().Puml(),
		Shape(fmt.Sprintf("%d", layerList.Length())).Puml(),
		n.Weights.Shape().Puml(),
		layerList.EdgeMap().Shape().Puml(),
		n.PumlId(),
		n.LayerInput.PumlId(),
	)
}

func (n *Network) ResultReset() {
	n.Result = NetworkResultNew()
}
