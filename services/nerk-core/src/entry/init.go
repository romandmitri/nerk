package entry

func init() {
	initEntryInfoMap()
}

func initEntryInfoMap() {
	for _, info := range entryInfoList {
		entryInfoMap[info.Type] = info
	}
}
