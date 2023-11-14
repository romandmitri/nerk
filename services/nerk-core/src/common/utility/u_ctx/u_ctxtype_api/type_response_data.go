package u_ctxtype_api

import (
	"encoding/json"
	"nerk-core/src/common/utility/u_json"
)

type ResponseData map[string]json.RawMessage

func ApiResponseDataNew() ResponseData {
	return ResponseData{}
}

func (d ResponseData) FeTo() json.RawMessage {
	return u_json.Encode(d)
}
