package u_storage

import (
	"nerk-core/src/common/utility/u_error"
	"os"
)

func Read(key Key) []byte {
	path := key.Absolute()
	data, err := os.ReadFile(path.String())
	u_error.Handle(err)
	return data
}
