package entry_api_type

import "nerk-core/src/common/utility/u_color"

type Route string

const RoutePrefix Route = "/api"

func (r Route) ColorCli() string {
	return u_color.CliCyan(r.String())
}

func (r Route) GetInfo() *RouteInfo {
	return routeInfoList.GetInfo(r)
}

func (r Route) String() string {
	return string(r)
}
