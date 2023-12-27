package mnist_01_file

import (
	"nerk-core/src/common/adapters/u_storage"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/modules/networks/mnist_01/mnist_01_type"
)

type ImportInstruction struct {
	Ctx u_ctx.Interface

	Network      *mnist_01_type.Network
	PathRelative u_storage.Key
}

type ImportResult struct {
	Json *Json
}

func Import(in ImportInstruction) *ImportResult {
	result := &ImportResult{}
	u_json.Decode(u_storage.Read(in.PathRelative), &result.Json)
	in.Network.Name = result.Json.Name
	in.Network.Layers = result.Json.Layers.Import(in.Network)
	return result
}
