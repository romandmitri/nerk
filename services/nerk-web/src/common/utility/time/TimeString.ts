import {getDateAsDate, getDateAsTime} from "@/src/common/utility/time/Date";
import {TimeMillisecond} from "@/src/common/utility/time/TimeMillisecond";
import {useTimeStampAsLocaleDateTime} from "@/src/common/utility/time/TimeStamp";

// 2023-05-18T11:05:48.086734Z
export type TimeString = string;

// https://carl-topham.com/articles/javascript-user-locale

export const getTimeStringAsDate = (ds: TimeString): string => getDateAsDate(new Date(ds));
export const getTimeStringAsTime = (ds: TimeString): string => getDateAsTime(new Date(ds));

export const getTimeStringMax = (dsList: TimeString[]): TimeString | undefined => {
	if (dsList.length == 0) {
		return undefined;
	}
	const tMax = Math.max(...dsList.map((ds) => new Date(ds).getTime()));
	if (!tMax) {
		return undefined;
	}
	return new Date(tMax).toISOString();
};

// 2023-05-18T11:05:48.086734Z
export const getTimeStringLocalDatetime = (timeString: TimeString): string => {
	const d = new Date(timeString);
	const t = d.getTime() / 1000;
	return useTimeStampAsLocaleDateTime(t);
};

export const getTimeStringAsTimeStamp = (d: TimeString): number => {
	return Date.parse(d);
};

export const getTimeStringFromTimeStamp = (t: EpochTimeStamp): TimeString => {
	const d = new Date(t);
	return d.toISOString().split("T")[0];
};

export const getRandomTimeString = (min: TimeString, max: TimeString): TimeString => {
	const d1 = getTimeStringAsTimeStamp(min);
	const d2 = getTimeStringAsTimeStamp(max);
	const d = new Date(d1 + Math.random() * (d2 - d1));
	return getTimeStringFromTimeStamp(d.getTime());
};

export const getRandomTimeStringFuture = (): TimeString => {
	const t1 = new Date().getTime();
	const dt1 = getTimeStringFromTimeStamp(t1 + TimeMillisecond.Day * 2);
	const dt2 = getTimeStringFromTimeStamp(t1 + TimeMillisecond.Day * 30);
	return getRandomTimeString(dt1, dt2);
};
