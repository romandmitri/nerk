package u_ctxtype_consumer_test

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_consumer"
	"nerk-core/src/common/utility/u_log"
	"testing"
	"time"
)

func TestContext(t *testing.T) {
	t.Parallel()

	ctx1 := u_ctxtype_consumer.ContextNewTest()

	ctx1.Log(u_log.LogInstruction{
		Level:    u_log.LevelDebug,
		Location: "u_ctxtype_consumer_test.TestContext",
		Logic:    "ctx1",
		Details:  u_log.Details{},
	})

	ctx1.EntryGet()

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
