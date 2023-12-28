package class_v1_file

import (
	"fmt"
	"nerk-core/src/common/adapters/u_storage"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/modules/networks/class_v1/class_v1_type"
)

type ExportInstruction struct {
	Network *class_v1_type.Network
}

type ExportResult struct {
	File *u_storage.WriteResult
	Json *Json
}

func Export(in ExportInstruction) *ExportResult {
	result := &ExportResult{}
	result.Json = &Json{
		Version: config.V.AppVersion,
		Name:    in.Network.Name,
		Result:  ResultFromNetwork(in.Network),
		Layers:  LayerListFromNetwork(in.Network.Layers),
	}
	result.File = u_storage.Write(u_storage.WriteInstruction{
		Data:     result.Json.Encode(),
		MimeType: u_mime.MimeTypeApplicationJson,
		Suffix:   fmt.Sprintf("-%f", in.Network.ResultTrain.Success.Percentage()),
	}).Pointer()
	return result
}
