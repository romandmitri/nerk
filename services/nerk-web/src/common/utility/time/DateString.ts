import {useTimeStampAsLocaleDate} from "@/src/common/utility/time/TimeStamp";

// 2023-05-18
export type DateString = string;

export const useDateStringAsLocaleDate = (s?: DateString): string | undefined => {
	const t = getDateStringAsTimeStamp(s);
	return useTimeStampAsLocaleDate(t);
};

export const getDateStringAsTimeStamp = (s?: DateString): EpochTimeStamp | undefined => {
	if (!s) {
		return undefined;
	}
	const d = Date.parse(s);
	if (isNaN(d)) {
		return undefined;
	}
	return d / 1000;
};
