package u_int

import "fmt"

type humanInterval struct {
	size int
	unit string
}

var humanIntervalList = []humanInterval{
	{1, ""},
	{1000, "K"},
	{1000 * 1000, "M"},
	{1000 * 1000 * 1000, "B"},
}

// GetHuman returns integer in a human-friendly format, ie: 5K, 10M, 3B, etc...
func GetHuman(in int) string {
	var interval humanInterval
	var size float64
	if in < humanIntervalList[1].size {
		return fmt.Sprintf("%d", in)
	}
	for _, interval = range humanIntervalList {
		if size = float64(in) / float64(interval.size); size < 1000 {
			return fmt.Sprintf("%.2f%s", size, interval.unit)
		}
	}
	return fmt.Sprintf("%.2f%s", size, interval.unit)
}
