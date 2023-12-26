package u_tmp

import (
	"fmt"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_mime"
	"os"
	"path/filepath"
	"time"
)

// File is a temporary file on the drive.
type File struct {
	MimeType     u_mime.MimeType
	PathAbsolute string // ie: "/tmp/2023/05/08/abc.png"
	PathFilename string // ie: "abc.png"
}

func FileNew(mimeType u_mime.MimeType) File {

	// TODO: reidenzon - Update format to "2006/01/02/15/04/05" as we scale... for easier debugging?!
	folder := time.Now().Format("2006/01/02")
	filename := u_guid.New().String()
	extension := mimeType.GetExtension()

	f := File{
		MimeType:     mimeType,
		PathAbsolute: fmt.Sprintf("%s/%s/%s.%s", config.V.AppTmp, folder, filename, extension),
		PathFilename: filename + "." + extension.String(),
	}

	err := os.MkdirAll(filepath.Dir(f.PathAbsolute), os.ModePerm)
	u_error.Handle(err)

	return f
}

func FileNewFromData(data *[]byte, mimeType u_mime.MimeType) File {
	f := FileNew(mimeType)
	err := os.WriteFile(f.PathAbsolute, *data, os.ModePerm)
	u_error.Handle(err)
	return f
}

func (f File) Pointer() *File {
	return &f
}

func (f File) Remove() {
	if _, err := os.Stat(f.PathAbsolute); err != nil {
		return
	}
	err := os.Remove(f.PathAbsolute)
	u_error.Handle(err)
}
