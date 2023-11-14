package socket

import (
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/entry/entry_api/entry_api_type"
)

const (
	ApiRouteSocket = entry_api_type.RoutePrefix + "/ws"
)

var ApiRoutes = entry_api_type.RouteInfoList{
	{
		Route:                ApiRouteSocket,
		Authorization:        entry_api_type.AuthorizationQueryJwt,
		Method:               u_http.MethodGet,
		ResponseCacheControl: u_http.CacheNone,
		Callback:             ApiSocket,
	},
}
