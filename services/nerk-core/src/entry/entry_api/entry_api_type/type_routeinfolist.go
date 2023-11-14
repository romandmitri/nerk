package entry_api_type

type RouteInfoList []RouteInfo

func (il *RouteInfoList) Append(i RouteInfo) {
	*il = append(*il, i)
}

func (il *RouteInfoList) GetInfo(r Route) *RouteInfo {
	for _, info := range *il {
		if info.Route == r {
			return info.Pointer()
		}
	}
	return nil
}
