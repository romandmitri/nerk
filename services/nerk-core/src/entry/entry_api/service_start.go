package entry_api

import (
	"fmt"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_jwt"
	"nerk-core/src/common/utility/u_log"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/entry/entry_api/entry_api_type"
	"nerk-core/src/entry/entry_cron"
	"net/http"
	"strings"
)

func Start(ctxBoot *u_ctxtype_boot.Context) {
	in := StartInstructionNew()
	StartWith(ctxBoot, in)
	go entry_cron.Start(ctxBoot)
	<-in.chOpen
	<-in.chClose
}

func StartWith(ctxBoot *u_ctxtype_boot.Context, in StartInstruction) *http.Server {

	for _, routeInfo := range entry_api_type.GetRouteInfoList() {
		http.HandleFunc(routeInfo.Route.String(), routeHandler(ctxBoot, routeInfo))
	}

	server := &http.Server{
		Addr: fmt.Sprintf(":%d", in.Port),
	}

	go func() {
		close(in.chOpen)
		err := server.ListenAndServe()
		if err != http.ErrServerClosed {
			u_error.Handle(err)
		}
		defer close(in.chClose)
	}()

	return server
}

func routeHandler(ctxBoot *u_ctxtype_boot.Context, info entry_api_type.RouteInfo) http.HandlerFunc {
	logger := u_log.Format(config.V.LogFormat).GetInfo().Logger
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := u_ctxtype_api.ContextNew(u_ctxtype_api.ContextInstruction{
			CtxBoot:        ctxBoot,
			Logger:         logger,
			Request:        r,
			ResponseWriter: w,
			RouteName:      u_ctxtype.RouteName(info.Route),
		})

		// TODO: reidenzon - Need recovery?!
		//defer m_error.Recover(func(r interface{}) {
		//	ctx.LogError("entry_api.routeHandler", "...recovered!", u_log.Details{
		//		"info":    info,
		//		"request": ctx.Request,
		//		"recover": r,
		//		"stack":   u_log.StackFromDebug(),
		//	})
		//})

		ctx.ResponseHeader(u_http.HeaderAccessControlAllowHeaders, "Authorization, Content-Media, X-Requested-With")
		ctx.ResponseHeader(u_http.HeaderAccessControlAllowMethods, "GET,HEAD,PUT,PATCH,POST,DELETE")
		ctx.ResponseHeader(u_http.HeaderAccessControlAllowOrigin, "*")

		cacheInfo := info.ResponseCacheControl.GetInfo()
		if cacheInfo.Control != "" {
			ctx.ResponseHeader(u_http.HeaderCacheControl, cacheInfo.Control)
		}

		if info.ResponseContentType != "" {
			ctx.ResponseHeader(u_http.HeaderContentType, info.ResponseContentType.String())
		}

		routeCall(ctx, info)
		routeRespond(ctx)
	}
}

func routeCall(ctx *u_ctxtype_api.Context, info entry_api_type.RouteInfo) {
	ctx.LogNotice("entry_api.routeCall", "Calling...", u_log.Details{
		"info":    info,
		"request": ctx.Request,
	})
	if routeVerify(ctx) {
		info.Callback(ctx)
	}
}

func routeVerify(ctx *u_ctxtype_api.Context) bool {
	return routeVerifyMethod(ctx) &&
		routeVerifyAuthorization(ctx)
}

func routeVerifyMethod(ctx *u_ctxtype_api.Context) bool {
	info := entry_api_type.Route(ctx.RouteName.String()).GetInfo()
	return info.Method.String() == ctx.Request.Method
}

func routeVerifyAuthorization(ctx *u_ctxtype_api.Context) bool {
	info := entry_api_type.Route(ctx.RouteName.String()).GetInfo()

	switch info.Authorization {
	case entry_api_type.AuthorizationPublic:
		headerAuthorization := ctx.RequestHeader(u_http.HeaderAuthorization)
		tokenString := strings.TrimPrefix(headerAuthorization, "Bearer ")
		routeVerifyAuthorizationJwt(ctx, u_jwt.TokenString(tokenString), false)
		return true

	case entry_api_type.AuthorizationHeaderJwt:
		headerAuthorization := ctx.RequestHeader(u_http.HeaderAuthorization)
		tokenString := strings.TrimPrefix(headerAuthorization, "Bearer ")
		return routeVerifyAuthorizationJwt(ctx, u_jwt.TokenString(tokenString), true)

	case entry_api_type.AuthorizationQueryJwt:
		tokenString := *ctx.RequestValueString("token")
		return routeVerifyAuthorizationJwt(ctx, u_jwt.TokenString(tokenString), true)
	}

	return false
}

func routeVerifyAuthorizationJwt(ctx *u_ctxtype_api.Context, tokenString u_jwt.TokenString, isExpected bool) bool {
	tokenStruct, err := tokenString.Parse(&u_jwt.ContentUserLogin{})
	if err != nil {
		if isExpected {
			ctx.Fail("entry_api.routeVerifyAuthorizationJwt")
			ctx.Fail(err.Error())
		}
		return false
	}
	ctx.SessionSet(u_ctxtype_api.SessionFromToken(tokenStruct))
	return true
}

func routeRespond(ctx *u_ctxtype_api.Context) {

	info := entry_api_type.Route(ctx.RouteName.String()).GetInfo()
	switch info.ResponseContentType {
	case u_mime.MimeTypeApplicationJson:
		ctx.ResponseWriter.WriteHeader(ctx.Response.Code.Int())
		responseBody := ctx.ResponseFeTo()
		_, err := ctx.ResponseWriter.Write(responseBody)
		u_error.Handle(err)
	}

	d := u_log.Details{
		"info":    info,
		"headers": u_http.HeaderMapFromHeaders(ctx.ResponseWriter.Header()),
	}

	if info.IsLogResponse {
		d["response"] = ctx.Response.FeTo()
	}

	ctx.LogNotice("entry_api.routeRespond", "Responding...", d)
}
