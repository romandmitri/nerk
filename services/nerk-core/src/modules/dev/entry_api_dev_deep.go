package dev

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_json"
)

func ApiDeep(ctx *u_ctxtype_api.Context) {
	ctx.Response.Data["deep"] = u_json.Encode(true)
	ctx.MessageSuccess("That's deep, bro!")
}
