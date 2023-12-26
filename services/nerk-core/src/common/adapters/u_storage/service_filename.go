package u_storage

import (
	"fmt"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_mime"
	"time"
)

type GenerateFilenameResult struct {
	Relative Key      // ie: "2023/05/08/abc.png"
	Filename Filename // ie: "abc.png"
}

func GenerateFilename(mimeType u_mime.MimeType, suffix string) GenerateFilenameResult {
	folder := GenerateFolder()
	filename := u_guid.New().String() + suffix
	extension := mimeType.GetExtension()
	return GenerateFilenameResult{
		Relative: Key(fmt.Sprintf("%s/%s.%s", folder, filename, extension)),
		Filename: Filename(fmt.Sprintf("%s.%s", filename, extension)),
	}
}

func GenerateFolder() string {
	// TODO: reidenzon - Update format to "2006/01/02/15/04/05" as we scale... for easier debugging?!
	//folder := time.Now().Format("2006/01/02")
	folder := time.Now().Format("2006/01")
	return folder
}
