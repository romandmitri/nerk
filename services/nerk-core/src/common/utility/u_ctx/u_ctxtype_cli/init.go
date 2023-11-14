package u_ctxtype_cli

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
)

func init() {
	u_ctxtype.RegisterEntry(u_ctxtype.EntryInfo{
		Entry: Entry,
		Color: u_color.ColorYellowLight,
	})
}
