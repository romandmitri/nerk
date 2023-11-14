package u_lang

func init() {
	initLanguageInfoMap()
}

func initLanguageInfoMap() {
	for _, info := range languageInfoList {
		languageInfoMap[info.Language] = info
	}
}
