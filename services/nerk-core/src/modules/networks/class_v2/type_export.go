package class_v2

import (
	"encoding/json"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_version"
)

type ExportNetwork struct {
	Version u_version.Version   `json:"version"`
	Learner ExportLearner       `json:"learner"`
	Builder BuilderType         `json:"builder"`
	Result  ExportNetworkResult `json:"result"`
	Weights ExportWeightMap     `json:"weights"`
	Layers  ExportLayerList     `json:"layers"`
}

func (s ExportNetwork) Encode() *[]byte {
	// TODO: reidenzon - Smaller size when encoded without indent!
	//out := []byte(u_json.Encode(s))
	out := []byte(u_json.EncodeIndent(s))
	return &out
}

type ExportNetworkResult struct {
	Test float64 `json:"test"`
}

type ExportLearner struct {
	Rate  Value `json:"rate"`
	Decay Value `json:"decay"`
}

type ExportLayerList []*ExportLayer

func (ll *ExportLayerList) Append(in *ExportLayer) {
	*ll = append(*ll, in)
}

type ExportLayer struct {
	Guid u_guid.GUID `json:"guid"`
	Name string      `json:"name"`

	LogicType LogicType       `json:"logicType"`
	Logic     json.RawMessage `json:"logic"`

	Inputs u_guid.GUIDList `json:"inputs"`
}

type ExportFilterInstruction struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	Stride int `json:"stride"`
}

func (f ExportFilterInstruction) Import() FilterInstruction {
	return FilterInstruction{
		Width:  f.Width,
		Height: f.Height,
		Stride: f.Stride,
	}
}

type ExportFilterList []ExportFilter

func (fl *ExportFilterList) Append(in ExportFilter) {
	*fl = append(*fl, in)
}

func (fl ExportFilterList) Import(in *Network) FilterList {
	list := FilterList{}
	for _, f := range fl {
		list.Append(&Filter{
			Bias:    in.Weights.Get(f.Bias),
			Weights: f.Weights.Import(in),
		})
	}
	return list
}

type ExportFilter struct {
	Bias    u_guid.GUID       `json:"bias"`
	Weights ExportWeightStack `json:"weights"`
}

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
	IsBias bool          `json:"isBias,omitempty"`
	Inputs ExportEdgeMap `json:"inputs,omitempty"`
}

type ExportEdgeMap map[u_guid.GUID]u_guid.GUID // k = Node.Guid, v = Weight.Guid

type ExportEdge struct {
	Weight u_guid.GUID `json:"weight"`
	Input  u_guid.GUID `json:"input"`
}

type ExportWeightMap map[u_guid.GUID]Value // k = Weight.Guid, v = Weight.Value

func (m ExportWeightMap) Import() WeightMap {
	_map := WeightMap{}
	for g, v := range m {
		_map.Append(&Weight{
			Guid:  g,
			Value: v,
		})
	}
	return _map
}

type ExportWeightStack []ExportWeightMatrix

func (s *ExportWeightStack) Append(in ExportWeightMatrix) {
	*s = append(*s, in)
}

func (s ExportWeightStack) Import(in *Network) WeightStack {
	stack := WeightStack{}
	for _, m := range s {
		stack.Append(m.Import(in))
	}
	return stack
}

type ExportWeightMatrix []ExportWeightVector

func (m *ExportWeightMatrix) Append(in ExportWeightVector) {
	*m = append(*m, in)
}

func (m ExportWeightMatrix) Import(in *Network) WeightMatrix {
	matrix := WeightMatrix{}
	for _, v := range m {
		matrix.Append(v.Import(in))
	}
	return matrix
}

type ExportWeightVector []u_guid.GUID

func (v *ExportWeightVector) Append(in u_guid.GUID) {
	*v = append(*v, in)
}

func (v ExportWeightVector) Import(in *Network) WeightVector {
	vector := WeightVector{}
	for _, w := range v {
		vector.Append(in.Weights.Get(w))
	}
	return vector
}

type ExportWeight struct {
	Guid  u_guid.GUID `json:"guid"`
	Value Value       `json:"value"`
}
