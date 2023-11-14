package u_url

func init() {
	initHostInfoMap()
}

func initHostInfoMap() {
	for _, info := range hostInfoList {
		hostInfoMap[info.Host] = info
	}
}
