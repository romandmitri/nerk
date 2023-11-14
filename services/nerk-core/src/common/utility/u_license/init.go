package u_license

func init() {
	initSourceManagerTypeInfoMap()
}

func initSourceManagerTypeInfoMap() {
	for _, info := range providerTypeInfoList {
		providerTypeInfoMap[info.Type] = info
	}
}
