package entry_api_type

var routeInfoList = RouteInfoList{}

func init() {
	initAuthorizationInfoMap()
}

func initAuthorizationInfoMap() {
	for _, info := range authorizationInfoList {
		authorizationInfoMap[info.Type] = info
	}
}
