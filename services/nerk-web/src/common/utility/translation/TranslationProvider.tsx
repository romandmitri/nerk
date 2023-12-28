import { LocalStorageKey } from "@/src/common/adapters/localStorage/LocalStorageKey";
import { consoleLog } from "@/src/common/utility/log/Log";
import { Language } from "@/src/common/utility/translation/Language";
import { getLanguageInfo, getLanguageValid } from "@/src/common/utility/translation/LanguageInfo";
import { TranslatableKey } from "@/src/common/utility/translation/TranslatableKey";
import { TranslationKeys } from "@/src/common/utility/translation/TranslationKeys";
import { cloneElement, createContext, isValidElement, ReactNode, useEffect, useState } from "react";
import reactStringReplace from "react-string-replace";

export interface TranslationContextInterface {
	Language: Language;
	LanguageSet: (ln: Language) => void;
	Translate: (key: TranslatableKey, keys?: TranslationKeys) => ReactNode;
	/** @deprecated TODO: reidenzon - Helper to find incomplete translations! */
	TranslateLater: (key: TranslatableKey | string, keys?: TranslationKeys) => ReactNode;
}

export const TranslationContext = createContext<TranslationContextInterface>({
	Language: Language.EnglishCanada,
	LanguageSet: () => null,
	Translate: () => null,
	TranslateLater: () => null,
});

interface Props {
	children: ReactNode;
}

export const TranslationProvider = (p: Props) => {
	const lnDefault = getLanguageValid((localStorage.getItem(LocalStorageKey.UserLanguage) ?? navigator?.language) as Language);
	const [ln, setLn] = useState<Language>(lnDefault);
	const lnInfo = getLanguageInfo(ln);

	const translate = (key: TranslatableKey, keys: TranslationKeys = {}): ReactNode => {
		let out: ReactNode[] | string = lnInfo.TranslationMap.get(key as TranslatableKey) || key;
		Object.entries(keys).forEach(([k, v]) => {
			out = reactStringReplace(out, `{${k}}`, () => {
				if (isValidElement(v)) {
					return cloneElement(v, { key: k });
				}
				return v;
			}) as ReactNode[];
		});
		return <>{out}</>;
	};

	useEffect(() => {
		/**
		 * REMINDER:
		 * Storage events ONLY occur in a different window... so this
		 * code run in another window.
		 */
		const onStorageEvent = (e: StorageEvent) => {
			consoleLog("TranslationProvider.onStorageEvent");
			if (e.key == LocalStorageKey.UserLanguage) {
				setLn(e.newValue as Language);
			}
		};
		window.addEventListener("storage", onStorageEvent);
		return () => {
			window.removeEventListener("storage", onStorageEvent);
		};
	}, []);

	const context: TranslationContextInterface = {
		Language: ln,
		LanguageSet: (ln: Language) => {
			localStorage.setItem(LocalStorageKey.UserLanguage, ln);
			setLn(ln);
		},
		Translate: translate,
		TranslateLater: (key, keys) => translate(key as TranslatableKey, keys),
	};

	return <TranslationContext.Provider value={context}>{p.children}</TranslationContext.Provider>;
};
