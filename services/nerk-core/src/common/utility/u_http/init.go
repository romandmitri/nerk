package u_http

func init() {
	initCacheMap()
	initMethodMap()
}

func initCacheMap() {
	for _, info := range cacheInfoList {
		cacheInfoMap[info.Type] = info
	}
}

func initMethodMap() {
	for _, info := range methodInfoList {
		methodInfoMap[info.Type] = info
	}
}
