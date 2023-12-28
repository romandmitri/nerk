import { doAlertError } from "@/src/common/components/alert/AlertService";
import { Config } from "@/src/common/config/Config";

const blackList: string[] = [
	//
	"doAlert",
	"CurrentUserProvider",
	"DemoProvider",
	// "SocketProvider",
	"Tooltip",
];

const whiteList: string[] = [
	//
	// "x",
	// "AlertItem",
	// "CurrentUserProvider",
	// "Formik",
	// "SocketProvider",
];

export const consoleCatch = (err: any) => {
	console.error(err);
	if (err instanceof Error) {
		doAlertError(err.message);
	}
};

export const consoleLog = (...args: any) => {
	if (Config.DebugIsLog && isLog(args)) {
		console.log(...args);
	}
};

const isLog = (args: any[]): boolean => {
	for (const s of blackList) {
		for (const a of args) {
			if (typeof a == "string") {
				if (a.startsWith(s)) {
					return false;
				}
			}
		}
	}
	for (const s of whiteList) {
		for (const a of args) {
			if (typeof a == "string") {
				if (a.startsWith(s)) {
					return true;
				}
			}
		}
	}
	if (Boolean(whiteList.length)) {
		return false;
	}
	return true;
};