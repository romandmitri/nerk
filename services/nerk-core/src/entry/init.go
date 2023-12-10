package entry

func init() {
	initEntryInfoMap()
}

func initEntryInfoMap() {
	for _, info := range typeInfoList {
		typeInfoMap[info.Type] = info
	}
}
