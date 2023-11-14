package u_httpadapter

import (
	"net/http"
)

type Result struct {
	In           Instruction
	Response     *http.Response
	ResponseBody []byte
}

func (r *Result) IsStatusOK() bool {
	if r == nil {
		return false
	}
	return r.Response.StatusCode == r.In.StatusOK
}
