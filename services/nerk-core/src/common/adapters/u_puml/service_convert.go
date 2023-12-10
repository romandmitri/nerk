package u_puml

import (
	"nerk-core/src/common/adapters/u_httpadapter"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_hex"
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_log"
)

func Convert(ctx u_ctx.Interface, in string) []byte {
	url := config.V.UrlDiagram + "/plantuml/svg/~h" + u_hex.Encode([]byte(in))
	result := u_httpadapter.Request(ctx, u_httpadapter.Instruction{
		Method: u_http.MethodGet,
		Url:    url,
	})
	if !result.IsStatusOK() {
		ctx.LogWarning("u_puml.Convert", "...in?!", u_log.Details{})
		println(in)
	}
	return result.ResponseBody
}
