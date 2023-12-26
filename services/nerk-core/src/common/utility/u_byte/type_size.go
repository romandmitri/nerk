package u_byte

import "nerk-core/src/common/utility/u_color"

type Size uint64

const (
	SizeByte     Size = 1
	SizeKiloByte      = 1024 * SizeByte
	SizeMegaByte      = 1024 * SizeKiloByte
	SizeGigaByte      = 1024 * SizeMegaByte
)

func (s Size) Cli() string {
	return u_color.CliBlue(GetHuman(s.Int64()))
}

func (s Size) Int64() uint64 {
	return uint64(s)
}
