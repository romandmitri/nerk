package u_hex

import (
	"encoding/hex"
	"nerk-core/src/common/utility/u_error"
)

func Decode(in string) []byte {
	out, err := hex.DecodeString(in)
	u_error.Handle(err)
	return out
}

func Encode(in []byte) string {
	return hex.EncodeToString(in)
}
