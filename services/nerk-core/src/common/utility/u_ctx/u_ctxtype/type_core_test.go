package u_ctxtype_test

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_log"
	"testing"
	"time"
)

func TestCore(t *testing.T) {
	t.Parallel()

	ctx1 := u_ctxtype.CoreNew(u_ctxtype.CoreInstruction{
		Logger: u_log.LoggerNull{},
	})

	ctx1.Log(u_log.LogInstruction{
		Level:    u_log.LevelDebug,
		Location: "u_ctxtype_test.TestCore",
		Logic:    "ctx1",
		Details:  u_log.Details{},
	})

	go func() {
		// TODO: reidenzon - Test timeout to confirm that Done() executed properly!
	}()

	go func() {
		time.Sleep(time.Millisecond)
		ctx1.Cancel()
	}()

	// This should NOT hang because Cancel() is called above!
	<-ctx1.Done()
}
