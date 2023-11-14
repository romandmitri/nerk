package cache

import (
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/entry/entry_api/entry_api_type"
)

const (
	ApiRouteCacheTester = entry_api_type.RoutePrefix + "/cache-tester"
)

var ApiRoutes = entry_api_type.RouteInfoList{
	{
		Route:               ApiRouteCacheTester,
		Authorization:       entry_api_type.AuthorizationPublic,
		Method:              u_http.MethodGet,
		ResponseContentType: u_mime.MimeTypeApplicationJson,
		IsLogResponse:       true,
		Callback:            ApiCacheTester,
	},
}
