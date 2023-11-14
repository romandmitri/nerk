package u_byte

import (
	"fmt"
)

const (
	SizeByte     uint64 = 1
	SizeKiloByte        = 1024 * SizeByte
	SizeMegaByte        = 1024 * SizeKiloByte
	SizeGigaByte        = 1024 * SizeMegaByte
)

type sizeInternal struct {
	size uint64
	unit string
}

var sizeIntervals = []sizeInternal{
	{SizeByte, "B"},
	{SizeKiloByte, "KB"},
	{SizeMegaByte, "MB"},
	{SizeGigaByte, "GB"},
}

// GetHuman returns file size bytes in a human-friendly format, ie: 5MB
func GetHuman(input uint64) string {
	for _, interval := range sizeIntervals {
		if size := float64(input) / float64(interval.size); size < 1024 {
			return fmt.Sprintf("%.1f%s", size, interval.unit)
		}
	}
	return ""
}
