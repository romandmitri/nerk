package u_color

func init() {
	initColorInfoMap()
}

func initColorInfoMap() {
	for _, info := range colorInfoList {
		colorInfoMap[info.Color] = info
	}
}
