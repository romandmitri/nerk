package u_storage

import (
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_mime"
	"time"
)

type GenerateFilenameResult struct {
	Relative string // ie: "2023/05/08/abc.png"
	Filename string // ie: "abc.png"
}

func GenerateFilename(mimeType u_mime.MimeType, suffix string) GenerateFilenameResult {
	folder := GenerateFolder()
	filename := u_guid.New().String() + suffix
	extension := mimeType.GetExtension()
	return GenerateFilenameResult{
		Relative: folder + "/" + filename + "." + extension,
		Filename: filename + "." + extension,
	}
}

func GenerateFolder() string {
	// TODO: reidenzon - Update format to "2006/01/02/15/04/05" as we scale... for easier debugging?!
	//folder := time.Now().Format("2006/01/02")
	folder := time.Now().Format("2006/01")
	return folder
}

func GetPathAbsolute(filename string) string {
	return config.V.AppRoot + "/data" + "/" + filename
}
