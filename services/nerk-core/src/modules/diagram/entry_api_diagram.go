package diagram

import (
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/entry/entry_api/entry_api_type"
)

const (
	ApiRouteDiagramSample = entry_api_type.RoutePrefix + "/diagram-sample"
)

var ApiRoutes = entry_api_type.RouteInfoList{
	{
		Route:                ApiRouteDiagramSample,
		Authorization:        entry_api_type.AuthorizationPublic,
		Method:               u_http.MethodGet,
		ResponseCacheControl: u_http.CacheNone,
		ResponseContentType:  u_mime.MimeTypeImageSvgXml,
		Callback:             ApiDiagramSample,
	},
}
