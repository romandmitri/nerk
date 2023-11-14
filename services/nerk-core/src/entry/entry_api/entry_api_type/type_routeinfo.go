package entry_api_type

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_mime"
)

type RouteInfo struct {
	Route         Route
	Authorization Authorization
	Method        u_http.Method

	ResponseCacheControl u_http.Cache
	ResponseContentType  u_mime.MimeType

	IsLogResponse bool

	Callback func(*u_ctxtype_api.Context)
}

// LogJson implements u_log.DetailsJson interface.
func (i RouteInfo) LogJson() json.RawMessage {
	return u_json.Encode(struct {
		Route               string `json:"route"`
		Authorization       string `json:"authorization"`
		Method              string `json:"method"`
		ResponseContentType string `json:"responseContentType"`
	}{
		Route:               i.Route.String(),
		Authorization:       i.Authorization.String(),
		Method:              i.Method.String(),
		ResponseContentType: i.ResponseContentType.String(),
	})
}

// LogTerm implements u_log.DetailsTerm interface.
func (i RouteInfo) LogTerm(c u_color.Color) string {
	return fmt.Sprintf(`
	Route: [%s %s]
	Authorization: [%s]
	ResponseContentType: [%s]
`,
		i.Method.ColorCli(),
		i.Route.ColorCli(),
		i.Authorization.ColorCli(),
		i.ResponseContentType.ColorCli(),
	)
}

func (i RouteInfo) Pointer() *RouteInfo {
	return &i
}
