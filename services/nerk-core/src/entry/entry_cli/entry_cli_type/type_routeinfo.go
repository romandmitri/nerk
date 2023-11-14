package entry_cli_type

import "nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"

type RouteInfo struct {
	Route    Route
	Callback func(*u_ctxtype_cli.Context)
}

func (i RouteInfo) Pointer() *RouteInfo {
	return &i
}
