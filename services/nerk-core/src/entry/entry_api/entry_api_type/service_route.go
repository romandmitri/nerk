package entry_api_type

func GetRouteInfoList() []RouteInfo {
	return routeInfoList
}

func Register(infoList RouteInfoList) {
	for _, info := range infoList {
		routeInfoList.Append(info)
	}
}
