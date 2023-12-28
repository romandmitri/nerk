export enum MimeType {
	ImageGif = "image/gif",
	ImageHeic = "image/heic",
	ImageHeif = "image/heif",
	ImageJpeg = "image/jpeg",
	ImageJpg = "image/jpg",
	ImagePng = "image/png",
	TextCsv = "text/csv",
	VideoMp4 = "video/mp4",
}

export interface MimeTypeInfo {
	MimeType: MimeType;
	Extension: string;
}

const mimeTypeInfoMap = new Map<MimeType, MimeTypeInfo>();
const mimeTypeInfoList: MimeTypeInfo[] = [
	{
		MimeType: MimeType.ImageGif,
		Extension: "gif",
	},
	{
		MimeType: MimeType.ImageHeic,
		Extension: "heic",
	},
	{
		MimeType: MimeType.ImageHeif,
		Extension: "heif",
	},
	{
		MimeType: MimeType.ImageJpeg,
		Extension: "jpeg",
	},
	{
		MimeType: MimeType.ImageJpg,
		Extension: "jpg",
	},
	{
		MimeType: MimeType.ImagePng,
		Extension: "png",
	},
	{
		MimeType: MimeType.TextCsv,
		Extension: "csv",
	},
	{
		MimeType: MimeType.VideoMp4,
		Extension: "mp4",
	},
];

mimeTypeInfoList.forEach((info) => mimeTypeInfoMap.set(info.MimeType, info));

export const getMimeTypeInfo = (mt: MimeType): MimeTypeInfo => {
	return (
		mimeTypeInfoMap.get(mt) || {
			MimeType: mt,
			Extension: "",
		}
	);
};
