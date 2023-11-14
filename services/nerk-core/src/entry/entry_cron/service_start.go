package entry_cron

import (
	"fmt"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cron"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_log"
	"time"
)

func Start(ctxBoot *u_ctxtype_boot.Context) {

	// TODO: reidenzon - Use a boot context instead!
	chQuit := make(chan bool)

	go Execute(ExecuteInstruction{
		CtxBoot: ctxBoot,
		Callback: func(cron *u_ctxtype_cron.Context) {
			//ctx.LogDebug("entry_cron.Start", "Heartbeat!", u_log.Details{})
		},
		Interval:  time.Second * 5,
		RouteName: "blank",
	})

	<-chQuit
}

type ExecuteInstruction struct {
	CtxBoot *u_ctxtype_boot.Context

	// Callback is the func to execute as specified Interval.
	Callback func(cron *u_ctxtype_cron.Context)

	// Interval is time.Duration between Callback execution.
	// Specifically: Callback Interval Callback Interval, etc... without overlap!
	Interval time.Duration

	// RouteName for logging purposes.
	RouteName u_ctxtype.RouteName
}

// Execute executives given ExecuteInstruction.Callback at specified ExecuteInstruction.Interval.
// The function must finish before ExecuteInstruction.Interval is restarted, thus functions that
// run longer than specified ExecuteInstruction.Interval do NOT overlap each other!
func Execute(in ExecuteInstruction) {
	time.AfterFunc(in.Interval, func() {
		ctx := u_ctxtype_cron.ContextNew(u_ctxtype_cron.ContextInstruction{
			CtxBoot:   in.CtxBoot,
			Logger:    u_log.LoggerTerm{},
			RouteName: in.RouteName,
		})
		defer u_error.Recover(func(r interface{}) {
			ctx.LogError("entry_cron.Execute", "...recovered!", u_log.Details{
				"in.Interval":  fmt.Sprintf("%s", in.Interval),
				"in.RouteName": in.RouteName,
				"recover":      r,
				"stack":        u_log.StackFromDebug(),
			})
		})
		defer Execute(in)
		in.Callback(ctx)
	})
}
