package entry

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/entry/entry_api"
	"nerk-core/src/entry/entry_cli"
)

type TypeInfo struct {
	Type  Type
	Start func(*u_ctxtype_boot.Context)
}

var typeInfoMap = make(map[Type]TypeInfo)
var typeInfoList = []TypeInfo{
	{
		Type:  TypeApi,
		Start: entry_api.Start,
	},
	{
		Type:  TypeCli,
		Start: entry_cli.Start,
	},
}
