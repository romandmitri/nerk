package entry

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/entry/entry_api"
	"nerk-core/src/entry/entry_cli"
)

type EntryInfo struct {
	Type  Entry
	Start func(*u_ctxtype_boot.Context)
}

var entryInfoMap = make(map[Entry]EntryInfo)
var entryInfoList = []EntryInfo{
	{
		Type:  EntryApi,
		Start: entry_api.Start,
	},
	{
		Type:  EntryCli,
		Start: entry_cli.Start,
	},
}
