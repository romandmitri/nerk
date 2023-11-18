package u_ctxtype_cli

import (
	"nerk-core/src/common/utility/u_bool"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_log"
	"nerk-core/src/common/utility/u_os"
)

// Context implements u_ctx.Interface interface.
type Context struct {
	CtxBoot   *u_ctxtype_boot.Context
	core      *u_ctxtype.Core
	RouteName u_ctxtype.RouteName
	Args      []string
}

type ContextInstruction struct {
	CtxBoot   *u_ctxtype_boot.Context
	Logger    u_log.LoggerInterface
	RouteName u_ctxtype.RouteName
	Args      []string
}

func ContextNew(in ContextInstruction) *Context {
	return &Context{
		CtxBoot: in.CtxBoot,
		core: u_ctxtype.CoreNew(u_ctxtype.CoreInstruction{
			Logger: in.Logger,
		}),
		RouteName: in.RouteName,
		Args:      in.Args,
	}
}

func ContextNewTest() *Context {
	return ContextNew(ContextInstruction{
		CtxBoot:   u_ctxtype_boot.ContextNewTest(),
		Logger:    u_log.LoggerNull{},
		RouteName: "test",
	})
}

//func (ctx *Context) AuditTo() *audit_type.Context {
//	return &audit_type.Context{
//		Entry: Entry.Pointer(),
//	}
//}

func (ctx *Context) Cancel() {
	ctx.core.Cancel()
}

func (ctx *Context) Done() <-chan struct{} {
	return ctx.core.Done()
}

func (ctx *Context) EntryGet() u_ctxtype.Entry {
	return Entry
}

func (ctx *Context) Fail(m string) {
	u_cli.PrintEndFail()
	u_error.Throw(m)
}

func (ctx *Context) GetArgKeyBool(key string) bool {
	v := u_os.GetArgKeyFromList(ctx.Args, key)
	if v == nil {
		return false
	}
	return u_bool.ParseString(*v)
}

func (ctx *Context) GetArgKeyString(key string) *string {
	return u_os.GetArgKeyFromList(ctx.Args, key)
}

func (ctx *Context) Log(in u_log.LogInstruction) {
	in.Ctx = ctx
	ctx.core.Log(in)
}

func (ctx *Context) LogDebug(location u_log.Location, logic u_log.Logic, details u_log.Details) {
	ctx.Log(u_log.LogInstruction{Level: u_log.LevelDebug, Location: location, Logic: logic, Details: details})
}

func (ctx *Context) LogInfo(location u_log.Location, logic u_log.Logic, details u_log.Details) {
	ctx.Log(u_log.LogInstruction{Level: u_log.LevelInformation, Location: location, Logic: logic, Details: details})
}

func (ctx *Context) LogNotice(location u_log.Location, logic u_log.Logic, details u_log.Details) {
	ctx.Log(u_log.LogInstruction{Level: u_log.LevelNotice, Location: location, Logic: logic, Details: details})
}

func (ctx *Context) LogWarning(location u_log.Location, logic u_log.Logic, details u_log.Details) {
	ctx.Log(u_log.LogInstruction{Level: u_log.LevelWarning, Location: location, Logic: logic, Details: details})
}

func (ctx *Context) LogError(location u_log.Location, logic u_log.Logic, details u_log.Details) {
	ctx.Log(u_log.LogInstruction{Level: u_log.LevelError, Location: location, Logic: logic, Details: details})
}

func (ctx *Context) LogPointList() u_log.PointList {
	return u_log.PointList{
		u_log.Point{Key: "", Value: ctx.EntryGet().String()},
		u_log.Point{Key: "r", Value: ctx.RouteName.String()},
	}
}
