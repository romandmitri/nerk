package cache

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_json"
	"time"
)

func ApiCacheTester(ctx *u_ctxtype_api.Context) {

	inCache := ctx.RequestValueString("cache")
	if inCache == nil {
		ctx.Fail("Missing [cache] key!")
		return
	}

	ctx.ResponseHeader(u_http.HeaderCacheControl, *inCache)

	ctx.Response.Data["timestamp"] = u_json.Encode(time.Now())
	ctx.MessageSuccess("...what time it is?!")
}
