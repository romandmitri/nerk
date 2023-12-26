package u_byte

import (
	"fmt"
)

type SizeInternal struct {
	Size Size
	Unit string
}

var SizeIntervals = []SizeInternal{
	{SizeByte, "B"},
	{SizeKiloByte, "KB"},
	{SizeMegaByte, "MB"},
	{SizeGigaByte, "GB"},
}

func GetHuman(in uint64) string {
	for _, interval := range SizeIntervals {
		if size := float64(in) / float64(interval.Size); size < 1024 {
			return fmt.Sprintf("%.1f%s", size, interval.Unit)
		}
	}
	return ""
}
