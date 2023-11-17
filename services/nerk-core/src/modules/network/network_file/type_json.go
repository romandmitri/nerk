package network_file

import (
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_version"
	"nerk-core/src/modules/network/network_type"
)

type Json struct {
	Version u_version.Version  `json:"version"`
	Name    network_type.Label `json:"name"`
	Result  Result             `json:"result"`
	Learner Learner            `json:"learner"`
	Layers  LayerList          `json:"layers"`
}

func (j Json) Encode() *[]byte {
	out := []byte(u_json.EncodeIndent(j))
	return &out
}
