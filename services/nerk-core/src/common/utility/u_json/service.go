package u_json

import (
	"bytes"
	"encoding/json"

	"nerk-core/src/common/utility/u_error"
)

func Decode(jsonRaw json.RawMessage, target interface{}) {
	err := json.Unmarshal(jsonRaw, &target)
	u_error.Handle(err)
}

func DecodeGeneric[Target any](in json.RawMessage) Target {
	var target Target
	err := json.Unmarshal(in, &target)
	u_error.Handle(err)
	return target
}

func DecodeWithError(jsonRaw json.RawMessage, target interface{}) error {
	return json.Unmarshal(jsonRaw, &target)
}

// Deprecated: TODO: reidenzon - Remove this work around, and pass error response for non-optional keys?
func DecodeObject(jsonRaw json.RawMessage, target interface{}) {
	if bytes.Compare(jsonRaw, []byte("")) == 0 {
		jsonRaw = json.RawMessage("{}")
	}
	err := json.Unmarshal(jsonRaw, &target)
	u_error.Handle(err)
}

func DecodeList(raw json.RawMessage) []json.RawMessage {
	rawList := make([]json.RawMessage, 0)
	Decode(raw, &rawList)
	return rawList
}

func Encode(v interface{}) json.RawMessage {
	jsonRaw, err := json.Marshal(v)
	u_error.Handle(err)
	return jsonRaw
}

func EncodePointer(v interface{}) *json.RawMessage {
	if v == nil {
		return nil
	}
	value := Encode(v)
	return &value
}

func EncodeIndent(v interface{}) json.RawMessage {
	//return Encode(v)
	jsonRaw, err := json.MarshalIndent(v, "", "\t")
	u_error.Handle(err)
	return jsonRaw
}

// IndentRaw
// https://gosamples.dev/pretty-print-json/
func IndentRaw(raw json.RawMessage) string {
	var prettyJSON bytes.Buffer
	err := json.Indent(&prettyJSON, raw, "", "\t")
	u_error.Handle(err)
	return prettyJSON.String()
}
