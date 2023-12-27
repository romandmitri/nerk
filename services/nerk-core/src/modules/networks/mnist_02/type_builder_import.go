package mnist_02

import (
	"nerk-core/src/common/adapters/u_storage"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
)

const BuilderTypeImport BuilderType = "builder-import"

type BuilderImport struct {
	Path u_storage.Key
}

func (b *BuilderImport) Build(in NetworkInstruction) *Network {

	// Results
	// #1 Test: __%

	ne := u_json.DecodeGeneric[*ExportNetwork](u_storage.Read(b.Path))

	n := &Network{
		Ctx:     in.Ctx,
		Guid:    u_guid.NewShort(),
		Builder: b,
		Nodes:   NodeMap{},
		Weights: ne.Weights.Import(),
		Learner: LearnerImport(ne.Learner),
		Losser:  &LosserL2{},
	}

	for _, inLayer := range ne.Layers {
		layer := LayerImport(n, inLayer)
		if n.LayerInput == nil {
			n.LayerInput = layer
		}
	}

	n.LayerTruth = n.Layers().Last()

	return n
}

func (b *BuilderImport) Type() BuilderType {
	return BuilderTypeImport
}
