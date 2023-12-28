export enum FileSize {
	Byte,
	Kilobyte,
	Megabyte,
	Gigabyte,
}

export type FileSizeBytes = number;

export interface FileSizeInfo {
	Size: FileSize;
	Bytes: FileSizeBytes;
	Unit: string;
}

const fileSizeInfoMap = new Map<FileSize, FileSizeInfo>();
const fileSizeInfoList: FileSizeInfo[] = [
	{
		Size: FileSize.Byte,
		Bytes: 1,
		Unit: "B",
	},
	{
		Size: FileSize.Kilobyte,
		Bytes: 1024,
		Unit: "kB",
	},
	{
		Size: FileSize.Megabyte,
		Bytes: 1024 * 1024,
		Unit: "MB",
	},
	{
		Size: FileSize.Gigabyte,
		Bytes: 1024 * 1024 * 1024,
		Unit: "MB",
	},
];

fileSizeInfoList.forEach((info) => fileSizeInfoMap.set(info.Size, info));

export const getFileSizeBytes = (v: number, s: FileSize): FileSizeBytes => {
	const info = getFileSizeInfo(s);
	return v * info.Bytes;
};

export const getFileSizeInfo = (s: FileSize): FileSizeInfo => {
	return fileSizeInfoMap.get(s) as FileSizeInfo;
};

export const getFileSizeHuman = (input: FileSizeBytes, d?: number): string => {
	let outputSize = 0;
	let output = "";

	fileSizeInfoList.every((info) => {
		outputSize = input / info.Bytes;
		if (outputSize < 1024) {
			output = `${outputSize.toFixed(d ?? 1)} ${info.Unit}`;
			return false;
		}
		return true;
	});

	return output;
};
