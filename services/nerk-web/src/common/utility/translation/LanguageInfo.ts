import { Language } from "@/src/common/utility/translation/Language";
import { TranslationMap, translationMapFromFile } from "@/src/common/utility/translation/TranslationMap";
import { _mapEnglishCanada } from "@/src/localization/en-CA";
import { _mapEnglishFrench } from "@/src/localization/fr-CA";

interface LanguageInfo {
	Language: Language;
	TranslationMap: TranslationMap;
	Name: string;
	NameShort: string;
}

const languageInfoMap = new Map<Language, LanguageInfo>();
const languageInfoList: LanguageInfo[] = [
	{
		Language: Language.EnglishCanada,
		TranslationMap: translationMapFromFile(_mapEnglishCanada),
		Name: "English",
		NameShort: "EN",
	},
	{
		Language: Language.FrenchCanada,
		TranslationMap: translationMapFromFile(_mapEnglishFrench),
		Name: "French",
		NameShort: "FR",
	},
];

languageInfoList.forEach((info) => languageInfoMap.set(info.Language, info));

export const getLanguageInfo = (ln: Language): LanguageInfo => {
	return languageInfoMap.get(ln) as LanguageInfo;
};

export const getLanguageInfoList = (): LanguageInfo[] => languageInfoList;

export const getLanguageValid = (ln: Language): Language => {
	const lnList = getLanguageInfoList().map((info) => info.Language);
	if (!lnList.includes(ln)) {
		return Language.EnglishCanada;
	}
	return ln;
};
