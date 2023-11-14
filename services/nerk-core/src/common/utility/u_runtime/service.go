package u_runtime

import (
	"encoding/json"
	"runtime"

	"nerk-core/src/common/utility/u_byte"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_json"
)

// GetMemoryAlloc returns color-coded currently allocated memory.
// https://pkg.go.dev/runtime#MemStats
func GetMemoryAlloc() string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return GetMemoryColorCli(m.Alloc)
}

func GetMemoryAllocHuman() string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return u_byte.GetHuman(m.Alloc)
}

// GetMemoryAllocMax return color-coded max allocated memory.
// https://pkg.go.dev/runtime#MemStats
func GetMemoryAllocMax() string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return GetMemoryColorCli(m.TotalAlloc)
}

func GetMemoryAllocMaxHuman() string {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	return u_byte.GetHuman(m.TotalAlloc)
}

// GetMemoryColorCli coverts bytes (of memory) to human-friendly color coded value.
func GetMemoryColorCli(bytes uint64) string {
	return u_color.CliColor(GetMemoryColor(bytes), u_byte.GetHuman(bytes))
}

// GetMemoryColor will attribute color to given memory value, in bytes.
func GetMemoryColor(bytes uint64) u_color.Color {

	color := u_color.ColorGrey

	// TODO: reidenzon - Compare against total available memory.
	// https://groups.google.com/g/golang-nuts/c/KMhLZbuZmxk
	bytesMax := 100 * u_byte.SizeMegaByte
	bytesFraction := float64(bytes) / float64(bytesMax)

	if bytesFraction > .50 {
		color = u_color.ColorRed
	} else if bytesFraction > .10 {
		color = u_color.ColorYellow
	} else if bytesFraction > .05 {
		color = u_color.ColorGreen
	}

	return color
}

func GetRuntimeFeTo() json.RawMessage {

	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	return u_json.Encode(struct {
		MemoryAlloc      string
		MemoryAllocTotal string
		MemoryHeapAlloc  string
		MemoryHeapSys    string
		MemorySys        string
		NumGoroutine     int
	}{
		MemoryAlloc:      u_byte.GetHuman(m.Alloc),
		MemoryAllocTotal: u_byte.GetHuman(m.TotalAlloc),
		MemoryHeapAlloc:  u_byte.GetHuman(m.HeapAlloc),
		MemoryHeapSys:    u_byte.GetHuman(m.HeapSys),
		MemorySys:        u_byte.GetHuman(m.Sys),
		NumGoroutine:     runtime.NumGoroutine(),
	})
}
