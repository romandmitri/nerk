package u_ctxtype

import (
	"nerk-core/src/common/utility/u_color"
)

type Entry string

func (e Entry) GetInfo() EntryInfo {
	if info, ok := entryInfoMap[e]; ok {
		return info
	}
	return EntryInfo{
		Entry: e,
		Color: u_color.ColorGrey,
	}
}

func (e Entry) Pointer() *Entry {
	return &e
}

func (e Entry) String() string {
	return string(e)
}
