package u_mime

import (
	"nerk-core/src/common/utility/u_color"
	"path/filepath"
	"strings"
)

type MimeType string

const (
	MimeTypeApplicationJson               MimeType = "application/json"
	MimeTypeApplicationXWWWFormURLEncoded MimeType = "application/x-www-form-urlencoded"
	MimeTypeImageGif                      MimeType = "image/gif"
	MimeTypeImageHeic                     MimeType = "image/heic"
	MimeTypeImageHeif                     MimeType = "image/heif"
	MimeTypeImageJpeg                     MimeType = "image/jpeg"
	MimeTypeImageJpg                      MimeType = "image/jpg"
	MimeTypeImagePng                      MimeType = "image/png"
	MimeTypeImageSvgXml                   MimeType = "image/svg+xml"
	MimeTypeVideoMp4                      MimeType = "video/mp4"
	MimeTypeTextHtml                      MimeType = "text/html"
	MimeTypeTextPlain                     MimeType = "text/plain"
)

func FromPath(in string) MimeType {
	return FromExtension(strings.TrimLeft(filepath.Ext(in), "."))
}

// FromExtension returns most-applicable type from known extensions.
// NOTE: It is NOT always possible to get appropriate MimeType from an Extension.
func FromExtension(extension string) MimeType {
	mimeType := MimeType("")
	for mt, info := range mimeTypeInfoMap {
		if info.Extension.String() == extension {
			mimeType = mt
		}
	}
	return mimeType
}

func (mt MimeType) ColorCli() string {
	return u_color.CliColor(mt.GetInfo().Color, mt.String())
}

// GetExtension returns Extension (ie: "json") for MimeType
func (mt MimeType) GetExtension() string {
	return string(mt.GetInfo().Extension)
}

func (mt MimeType) GetInfo() MimeTypeInfo {
	if info, ok := mimeTypeInfoMap[mt]; ok {
		return info
	}
	return MimeTypeInfo{
		Color:     u_color.ColorGrey,
		Extension: "",
	}
}

func (mt MimeType) GetListValidString() []string {
	var list []string
	for _, info := range mimeTypeInfoList {
		list = append(list, info.Type.String())
	}
	return list
}

func (mt MimeType) IsValid() bool {
	_, ok := mimeTypeInfoMap[mt]
	return ok
}

func (mt MimeType) String() string {
	return string(mt)
}
