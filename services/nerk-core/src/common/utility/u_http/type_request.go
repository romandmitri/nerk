package u_http

import (
	"encoding/json"
	"nerk-core/src/common/utility/u_json"
	"net/http"
)

type Request struct {
	Headers       HeaderMap `json:"headers"`
	Host          string    `json:"host"`
	Method        Method    `json:"method"`
	RemoteAddress string    `json:"remoteAddress"`
	//RequestBody   string    `json:"requestBody,omitempty"`
	RequestUri string `json:"requestUri"`
}

func RequestFromDb(jsonRaw json.RawMessage) Request {
	var r Request
	u_json.Decode(jsonRaw, &r)
	return r
}

func RequestFromRequest(r *http.Request) Request {
	return Request{
		Headers:       HeaderMapFromHeaders(r.Header),
		Host:          r.Host,
		Method:        Method(r.Method),
		RemoteAddress: r.RemoteAddr,
		RequestUri:    r.RequestURI,
	}
}

func (r Request) DbTo() json.RawMessage {
	return u_json.Encode(r)
}

func (r Request) Pointer() *Request {
	return &r
}
