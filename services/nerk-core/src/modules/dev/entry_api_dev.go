package dev

import (
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/entry/entry_api/entry_api_type"
)

const (
	ApiRouteRoot = "/"
	ApiRouteDeep = entry_api_type.RoutePrefix + "/"
)

var ApiRoutes = entry_api_type.RouteInfoList{
	{
		Route:                ApiRouteRoot,
		Authorization:        entry_api_type.AuthorizationPublic,
		Method:               u_http.MethodGet,
		ResponseCacheControl: u_http.CacheNone,
		ResponseContentType:  u_mime.MimeTypeApplicationJson,
		Callback:             ApiRoot,
	},
	{
		Route:                ApiRouteDeep,
		Authorization:        entry_api_type.AuthorizationPublic,
		Method:               u_http.MethodGet,
		ResponseCacheControl: u_http.CacheNone,
		ResponseContentType:  u_mime.MimeTypeApplicationJson,
		Callback:             ApiDeep,
	},
}
