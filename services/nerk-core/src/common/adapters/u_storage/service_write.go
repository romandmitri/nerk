package u_storage

import (
	"nerk-core/src/common/utility/u_byte"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_mime"
	"os"
	"path/filepath"
)

type WriteInstruction struct {
	Data     *[]byte
	MimeType u_mime.MimeType
	Suffix   string
}

type WriteResult struct {
	PathHost     Host     // ie: "/src/romandmitri/nerk/services/nerk-core/data/2023/05/08/abc.png"
	PathAbsolute Absolute // ie: "/src/data/2023/05/08/abc.png"
	PathKey      Key      // ie: "2023/05/08/abc.png"
	PathFilename Filename // ie: "abc.png"

	Size u_byte.Size
}

func Write(in WriteInstruction) WriteResult {

	var err error

	// TODO: reidenzon - Make a volume for this... or use a real bucket!
	r := GenerateFilename(in.MimeType, in.Suffix)
	absolute := r.Relative.Absolute()
	host := r.Relative.Host()

	err = os.MkdirAll(filepath.Dir(absolute.String()), os.ModePerm)
	u_error.Handle(err)

	err = os.WriteFile(absolute.String(), *in.Data, os.ModePerm)
	u_error.Handle(err)

	fi, err := os.Stat(absolute.String())

	return WriteResult{
		PathHost:     host,
		PathAbsolute: absolute,
		PathKey:      r.Relative,
		PathFilename: r.Filename,
		Size:         u_byte.Size(fi.Size()),
	}
}

func (r WriteResult) Pointer() *WriteResult {
	return &r
}
