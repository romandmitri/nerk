package class_v2

import (
	"fmt"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/adapters/u_storage"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/common/utility/u_thread"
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

	Threads *u_thread.Manager

	Result *NetworkResult
}

func NetworkNew(ctx u_ctx.Interface, b Builder) *Network {
	n := &Network{
		Ctx:               ctx,
		Guid:              u_guid.NewShort(),
		Builder:           b,
		InstanceListTrain: InstanceList{},
		InstanceListTest:  InstanceList{},
		Nodes:             NodeMap{},
		Weights:           WeightMap{},
		Learner:           &Learner{Rate: 0.012, Decay: .98},
		Losser:            &LosserL2{},
		Threads:           u_thread.ManagerNew(ctx, 4),
	}
	return n
}

func (n *Network) ApplyInstance(in *Instance) {
	n.LayerInput.ApplyInstance(in)
	in.Result = InstanceResultNew(n)
}

func (n *Network) BackPropagate(in *Instance) {
	n.LayerTruth.BackPropagateDelta(in)
	n.LayerTruth.BackPropagateWeight(in)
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

func (n *Network) ExportCli() {
	u_cli.PrintLn("")
	u_cli.Print("Exporting... ")
	file := u_storage.Write(u_storage.WriteInstruction{
		Data:     n.Export(),
		MimeType: u_mime.MimeTypeApplicationJson,
		Suffix:   fmt.Sprintf("-%f", n.Result.Test.Percentage()),
	})
	u_cli.PrintEndOk()
	u_cli.PrintLn(fmt.Sprintf("↳ File... size[%s] key[%s]",
		file.Size.Cli(),
		file.PathKey.Cli(),
	))
	u_cli.PrintLn(fmt.Sprintf("↳ File... host[%s]",
		file.PathHost.Cli(),
	))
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
	out := ""
	out += fmt.Sprintf(`
rectangle %s [
**Network**
==
builder: %s
nodes: %s
layers: %s
weights: %s
edges: %s
]
`,
		n.PumlId(),
		n.Builder.Type().Puml(),
		n.Nodes.Shape().Puml(),
		Shape(fmt.Sprintf("%d", layerList.Length())).Puml(),
		n.Weights.Shape().Puml(),
		layerList.EdgeMap().Shape().Puml(),
	)
	out += fmt.Sprintf("\n%s .> %s\n", n.PumlId(), n.LayerInput.PumlId())
	return out
}

func (n *Network) ResultReset() {
	n.Result = NetworkResultNew()
}
