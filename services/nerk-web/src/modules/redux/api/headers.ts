import { LocalStorageKey } from "@/src/common/adapters/localStorage/LocalStorageKey";
import { Config } from "@/src/common/config/Config";
import { Header } from "@/src/common/utility/http/Header";
import { fetchBaseQuery } from "@reduxjs/toolkit/dist/query/react";

export const createApiFetchBaseQuery = fetchBaseQuery({
	baseUrl: `${Config.UrlBase}/api`,
	prepareHeaders: (headers: Headers) => {
		headers.set(Header.AppVersion, Config.AppVersion);

		const token = localStorage.getItem(LocalStorageKey.UserToken);
		if (token) {
			headers.set(Header.Authorization, `Bearer ${token}`);
		}

		const language = localStorage.getItem(LocalStorageKey.UserLanguage);
		if (language) {
			headers.set(Header.AcceptLanguage, language);
		}

		return headers;
	},
});
