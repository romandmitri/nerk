package u_mime

func init() {
	initMimeTypeInfoMap()
}

func initMimeTypeInfoMap() {
	for _, info := range mimeTypeInfoList {
		mimeTypeInfoMap[info.Type] = info
	}
}
