package u_ctxtype_test

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_test"
	"testing"
)

func TestEntry(t *testing.T) {
	t.Parallel()

	e1 := u_ctxtype.Entry("")
	e1.GetInfo()
	e1.Pointer()

	e2 := u_ctxtype.Entry("alpha")
	u_ctxtype.RegisterEntry(u_ctxtype.EntryInfo{
		Entry: e2,
		Color: u_color.ColorRed,
	})
	ei2 := e2.GetInfo()
	u_test.Assert(t, ei2.Color == u_color.ColorRed, "ei2.Color", u_color.ColorRed, ei2.Color)
}
