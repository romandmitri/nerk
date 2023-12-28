import { TranslatableKey } from "@/src/common/utility/translation/TranslatableKey";
import { Translation } from "@/src/common/utility/translation/Translation";

export type TranslationMap = Map<TranslatableKey, Translation>;

export const translationMapFromFile = (json: Record<TranslatableKey | string, Translation>): TranslationMap => {
	return new Map(Object.entries(json)) as TranslationMap;
};
