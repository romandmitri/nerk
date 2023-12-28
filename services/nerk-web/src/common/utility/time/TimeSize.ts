import { TimeMillisecond } from "@/src/common/utility/time/TimeMillisecond";

export enum TimeUnit {
	Millisecond,
	Second,
	Minute,
	Hour,
	Day,
}

export interface TimeUnitInfo {
	Unit: TimeUnit;
	Size: TimeMillisecond;
	Text: string;
}

const fileSizeInfoMap = new Map<TimeUnit, TimeUnitInfo>();
const fileSizeInfoList: TimeUnitInfo[] = [
	{
		Unit: TimeUnit.Millisecond,
		Size: TimeMillisecond.Millisecond,
		Text: "ms",
	},
	{
		Unit: TimeUnit.Second,
		Size: TimeMillisecond.Second,
		Text: "s",
	},
	{
		Unit: TimeUnit.Minute,
		Size: TimeMillisecond.Minute,
		Text: "m",
	},
	{
		Unit: TimeUnit.Hour,
		Size: TimeMillisecond.Hour,
		Text: "h",
	},
	{
		Unit: TimeUnit.Day,
		Size: TimeMillisecond.Day,
		Text: "d",
	},
];

fileSizeInfoList.forEach((info) => fileSizeInfoMap.set(info.Unit, info));

export const getTimeSizeInfo = (s: TimeUnit): TimeUnitInfo => {
	return fileSizeInfoMap.get(s) as TimeUnitInfo;
};

export const getTimeSizeHuman = (input: EpochTimeStamp, lengthMax?: number, minSize?: TimeUnit): string => {
	const length = lengthMax ?? 2;
	const minUnit = minSize ?? TimeUnit.Millisecond;

	let inputRemainder = input;
	let outputList: string[] = [];

	[...fileSizeInfoList].reverse().every((info) => {
		if (info.Unit == minUnit) {
			return false;
		}
		const outputSize = Math.floor(inputRemainder / info.Size);
		if (outputSize > 0) {
			inputRemainder -= outputSize * info.Size;
			outputList.push(`${outputSize.toFixed(0)}${info.Text}`);
			return outputList.length < length && inputRemainder > 0;
		}

		return outputList.length < 1;
	});
	return outputList.join(" ");
};
