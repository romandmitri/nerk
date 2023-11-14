package u_log

func init() {
	initFormatInfoMap()
	initLevelInfoMap()

	go QueueListen()
}

func initFormatInfoMap() {
	for _, info := range formatInfoList {
		formatInfoMap[info.Format] = info
	}
}

func initLevelInfoMap() {
	for _, info := range levelInfoList {
		levelInfoMap[info.Level] = info
	}
}
