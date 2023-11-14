package u_ctxtype

import "nerk-core/src/common/utility/u_color"

type EntryInfo struct {
	Entry Entry
	Color u_color.Color
}

var entryInfoMap = make(map[Entry]EntryInfo)
