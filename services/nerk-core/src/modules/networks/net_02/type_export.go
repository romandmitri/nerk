package net_02

import (
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_version"
)

type ExportBuilder interface{}

type ExportNetwork struct {
	Version u_version.Version `json:"version"`
	Builder ExportBuilder     `json:"builder"`
	Layers  ExportLayerList   `json:"layers"`
}

func (s ExportNetwork) Encode() *[]byte {
	// TODO: reidenzon - Smaller size when encoded without indent!
	//out := []byte(u_json.Encode(s))
	out := []byte(u_json.EncodeIndent(s))
	return &out
}

type ExportLayerList []*ExportLayer

func (ll *ExportLayerList) Append(in *ExportLayer) {
	*ll = append(*ll, in)
}

type ExportLayer struct {
	Guid u_guid.GUID `json:"guid"`
	Name string      `json:"name"`

	LogicType LogicType   `json:"logicType"`
	Logic     ExportLogic `json:"logic"`

	Inputs u_guid.GUIDList `json:"inputs"`
}

type ExportLogic interface{}

type ExportNodeStack []ExportNodeMatrix

func (s *ExportNodeStack) Append(in ExportNodeMatrix) {
	*s = append(*s, in)
}

type ExportNodeMatrix []ExportNodeVector

func (m *ExportNodeMatrix) Append(in ExportNodeVector) {
	*m = append(*m, in)
}

type ExportNodeVector []*ExportNode

func (v *ExportNodeVector) Append(in *ExportNode) {
	*v = append(*v, in)
}

type ExportNode struct {
	Guid   u_guid.GUID   `json:"guid"`
	Inputs ExportEdgeMap `json:"inputs"`
}

type ExportEdgeMap map[u_guid.GUID]u_guid.GUID // k = Node.Guid, v = Weight.Guid

type ExportEdge struct {
	Weight u_guid.GUID `json:"weight"`
	Input  u_guid.GUID `json:"input"`
}

type ExportWeightMap map[u_guid.GUID]Value // k = Weight.Guid, v = Value

type ExportWeight struct {
	Guid  u_guid.GUID `json:"guid"`
	Value Value       `json:"value"`
}
