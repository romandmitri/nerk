package u_mime

import "nerk-core/src/common/utility/u_color"

type MimeTypeInfo struct {
	Type      MimeType
	Color     u_color.Color
	Extension FileExtension
}

var mimeTypeInfoMap = make(map[MimeType]MimeTypeInfo)
var mimeTypeInfoList = []MimeTypeInfo{
	{
		Type:      MimeTypeApplicationJson,
		Color:     u_color.ColorCyan,
		Extension: "json",
	},
	{
		Type:      MimeTypeImageGif,
		Color:     u_color.ColorGreen,
		Extension: "gif",
	},
	{
		Type:      MimeTypeImageHeic,
		Color:     u_color.ColorGreen,
		Extension: "heic",
	},
	{
		Type:      MimeTypeImageHeif,
		Color:     u_color.ColorGreen,
		Extension: "heif",
	},
	{
		Type:      MimeTypeImageJpeg,
		Color:     u_color.ColorGreen,
		Extension: "jpeg",
	},
	{
		Type:      MimeTypeImageJpg,
		Color:     u_color.ColorGreen,
		Extension: "jpg",
	},
	{
		Type:      MimeTypeImagePng,
		Color:     u_color.ColorGreen,
		Extension: "png",
	},
	{
		Type:      MimeTypeImageSvgXml,
		Color:     u_color.ColorGreen,
		Extension: "svg",
	},
	{
		Type:      MimeTypeVideoMp4,
		Color:     u_color.ColorMagenta,
		Extension: "mp4",
	},
	{
		Type:      MimeTypeTextHtml,
		Color:     u_color.ColorBlue,
		Extension: "html",
	},
	{
		Type:      MimeTypeTextPlain,
		Color:     u_color.ColorBlue,
		Extension: "txt",
	},
}
