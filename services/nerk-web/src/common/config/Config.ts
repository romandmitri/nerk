import { getBoolean } from "@/src/common/utility/boolean/Boolean";

const initBoolean = (key: string, defaultValue: boolean): boolean => {
	return getBoolean(initString(key, ""), defaultValue);
};
const initNumber = (key: string, defaultValue: number): number => {
	const v = initString(key, "");
	const n = Number(v);
	if (v == "" || isNaN(n)) {
		return defaultValue;
	}
	return n;
};
const initString = (key: string, defaultValue: string): string => {
	const w = window as { [key: string]: any };
	const v = (w["_envs"][key] || "").trim();
	if (v == "") {
		return defaultValue;
	}
	return v;
};

export const Config = {
	AppVersion: initString("NERK_WEB_APP_VERSION", ""),
	DebugIsLog: initBoolean("NERK_WEB_DEBUG_IS_LOG", false),
	GitCommitShort: initString("NERK_WEB_GIT_COMMIT_SHORT", ""),
	Title: initString("NERK_WEB_TITLE", "Nerk"),
	UrlBase: initString("NERK_WEB_URL_BASE", ""),
	UrlPath: initString("NERK_WEB_URL_PATH", ""),
};
