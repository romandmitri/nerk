import {TimeMillisecond} from "@/src/common/utility/time/TimeMillisecond";

// 08:00, 21:00, etc...
export type HourMinute = string;

export type HourMinuteStruct = {
	hours: number;
	minutes: number;
};

export const getHourMinuteAsDate = (hm: HourMinute, dateOffset: number): Date => {
	const n = new Date();
	return new Date(
		// Date.UTC(
		//
		n.getUTCFullYear(),
		n.getUTCMonth(),
		n.getUTCDate() + dateOffset,
		Number(hm.substr(0, 2)),
		Number(hm.substr(3, 2))
		// )
	);
};

export const getHourMinuteAsDuration = (hm?: HourMinute): number => {
	return getHourMinuteRangeAsDuration("00:00", hm ?? "00:00"); // minutes
};

export const getHourMinuteAsLocaleString = (hm: HourMinute, isTimeZone?: boolean): string | undefined => {
	const d1 = getHourMinuteAsDate(hm, 0);
	const locale = navigator?.language ?? "en-CA";
	let out = d1.toLocaleString(locale, { hour: "numeric", minute: "2-digit" }); // .replace(" ", "");
	if (isTimeZone) {
		const tz = new Date().toLocaleDateString(locale, { timeZoneName: "short" }).split(" ")[1];
		out += " " + tz;
	}
	return out;
};

export const getHourMinuteAsStruct = (hm?: HourMinute): HourMinuteStruct => {
	const minutes = getHourMinuteAsDuration(hm);
	const hours = Math.floor(minutes / 60);
	return {
		hours: hours,
		minutes: minutes - hours * 60,
	};
};

export const getHourMinuteFromStruct = (v?: HourMinuteStruct): HourMinute => {
	if (v) {
		return getHourMinuteFromTimeInMinutes(v.hours * 60 + v.minutes);
	}
	return "00:00";
};

export const getHourMinuteFromTimeInMinutes = (d: number): HourMinute => {
	const h = Math.floor(d / 60);
	const m = d % 60;
	return (h + "").padStart(2, "0") + ":" + (m + "").padStart(2, "0");
};

export const getHourMinuteRangeAsDuration = (hm1: HourMinute, hm2: HourMinute): number => {
	const d1 = getHourMinuteAsDate(hm1, 0);
	const d2 = getHourMinuteAsDate(hm2, 0);
	const d = d2.getTime() - d1.getTime(); // milliseconds
	return d / TimeMillisecond.Minute;
};

export const getHourMinuteRangeAsLocalString = (hm1: HourMinute, hm2: HourMinute): string | undefined => {
	const t1 = getHourMinuteAsLocaleString(hm1, false);
	const t2 = getHourMinuteAsLocaleString(hm2, false);
	return t1 + " - " + t2; //  + " " + tz;
};