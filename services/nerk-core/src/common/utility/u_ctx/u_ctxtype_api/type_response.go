package u_ctxtype_api

import (
	"encoding/json"
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_message"
	"net/http"
)

type Response struct {
	Code     u_http.Status
	Data     ResponseData
	Messages u_message.MessageList
	Session  *Session
}

func ResponseNew() Response {
	return Response{
		Code:     http.StatusOK,
		Data:     ApiResponseDataNew(),
		Messages: u_message.MessageList{},
	}
}

func (r Response) FeTo() json.RawMessage {
	//time.Sleep(time.Second)
	return u_json.EncodeIndent(struct {
		Code     u_http.Status   `json:"code"`
		Data     json.RawMessage `json:"data"`
		Messages json.RawMessage `json:"messages"`
		Session  json.RawMessage `json:"session"`
	}{
		Code:     r.Code,
		Data:     r.Data.FeTo(),
		Messages: r.Messages.FeTo(),
		Session:  r.Session.FeTo(),
	})
}
