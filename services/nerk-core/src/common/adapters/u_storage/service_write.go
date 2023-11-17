package u_storage

import (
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
	Absolute string // ie: "/src/data/2023/05/08/abc.png"
	Relative string // ie: "2023/05/08/abc.png"
	Filename string // ie: "abc.png"
}

func Write(in WriteInstruction) WriteResult {

	var err error

	// TODO: reidenzon - Make a volume for this... or use a real bucket!
	r := GenerateFilename(in.MimeType, in.Suffix)
	absolute := GetPathAbsolute(r.Relative)

	err = os.MkdirAll(filepath.Dir(absolute), os.ModePerm)
	u_error.Handle(err)

	err = os.WriteFile(absolute, *in.Data, os.ModePerm)
	u_error.Handle(err)

	return WriteResult{
		Absolute: absolute,
		Relative: r.Relative,
		Filename: r.Filename,
	}
}

func (r WriteResult) Pointer() *WriteResult {
	return &r
}
