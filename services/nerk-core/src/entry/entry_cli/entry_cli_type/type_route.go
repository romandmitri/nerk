package entry_cli_type

type Route string

func (r Route) GetInfo() *RouteInfo {
	return routeInfoList.GetInfo(r)
}

func (r Route) String() string {
	return string(r)
}
