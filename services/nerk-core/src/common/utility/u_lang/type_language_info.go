package u_lang

type LanguageInfo struct {
	Language Language
}

var languageInfoMap = make(map[Language]LanguageInfo)
var languageInfoList = []LanguageInfo{
	{
		Language: LanguageEnglishCanada,
	},
	{
		Language: LanguageFrenchCanada,
	},
}
