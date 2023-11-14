package u_storage

import (
	"nerk-core/src/common/utility/u_error"
	"os"
)

func Read(filename string) []byte {
	path := GetPathAbsolute(filename)
	data, err := os.ReadFile(path)
	u_error.Handle(err)
	return data
}
