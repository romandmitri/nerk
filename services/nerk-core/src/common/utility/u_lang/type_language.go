package u_lang

type Language string

const (
	LanguageEnglishCanada Language = "en-CA"
	LanguageFrenchCanada  Language = "fr-CA"
)

func LanguageFromString(value string) Language {
	for _, info := range languageInfoList {
		if info.Language == Language(value) {
			return info.Language
		}
	}
	return LanguageEnglishCanada
}

func (l Language) String() string {
	return string(l)
}
