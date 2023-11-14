package entry_cli

import (
	"fmt"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/common/utility/u_log"
	"nerk-core/src/common/utility/u_os"
	"nerk-core/src/entry/entry_cli/entry_cli_type"
	"os"
)

func Start(ctxBoot *u_ctxtype_boot.Context) {
	route := entry_cli_type.Route(u_os.GetArgIndex(2))
	ctx := u_ctxtype_cli.ContextNew(u_ctxtype_cli.ContextInstruction{
		CtxBoot:   ctxBoot,
		Logger:    u_log.LoggerTerm{},
		RouteName: u_ctxtype.RouteName(route),
		Args:      os.Args,
	})
	routeCall(ctx)
}

func routeCall(ctx *u_ctxtype_cli.Context) {
	info := entry_cli_type.Route(ctx.RouteName.String()).GetInfo()
	if info == nil {
		ctx.Fail(fmt.Sprintf("entry_cli.routeCall [%s]", ctx.RouteName))
	}
	info.Callback(ctx)
}
