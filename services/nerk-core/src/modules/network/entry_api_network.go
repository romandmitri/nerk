package network

import (
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/entry/entry_api/entry_api_type"
)

const (
	ApiRouteNetworkClassify = entry_api_type.RoutePrefix + "/network-classify"
	ApiRouteNetworkDiagram  = entry_api_type.RoutePrefix + "/network-diagram"
)

var ApiRoutes = entry_api_type.RouteInfoList{
	{
		Route:                ApiRouteNetworkClassify,
		Authorization:        entry_api_type.AuthorizationPublic,
		Method:               u_http.MethodGet,
		ResponseCacheControl: u_http.CacheNone,
		ResponseContentType:  u_mime.MimeTypeApplicationJson,
		IsLogResponse:        true,
		Callback:             ApiNetworkClassify,
	},
	{
		Route:                ApiRouteNetworkDiagram,
		Authorization:        entry_api_type.AuthorizationPublic,
		Method:               u_http.MethodGet,
		ResponseCacheControl: u_http.CacheNone,
		ResponseContentType:  u_mime.MimeTypeImageSvgXml,
		Callback:             ApiNetworkDiagram,
	},
}
