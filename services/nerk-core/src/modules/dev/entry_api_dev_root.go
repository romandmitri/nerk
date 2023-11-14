package dev

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_json"
)

func ApiRoot(ctx *u_ctxtype_api.Context) {
	ctx.Response.Data["root"] = u_json.Encode(true)
	ctx.MessageSuccess("You made it!")
}
