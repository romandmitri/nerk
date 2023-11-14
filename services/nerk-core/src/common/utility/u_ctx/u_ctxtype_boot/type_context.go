package u_ctxtype_boot

import (
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_log"
)

// Context implements u_ctx.Interface interface.
type Context struct {
	core *u_ctxtype.Core
}

type ContextInstruction struct {
	Logger u_log.LoggerInterface
}

func ContextNew(in ContextInstruction) *Context {
	return &Context{
		core: u_ctxtype.CoreNew(u_ctxtype.CoreInstruction{
			Logger: in.Logger,
		}),
	}
}

func ContextNewTest() *Context {
	return ContextNew(ContextInstruction{
		Logger: u_log.LoggerNull{},
		//Logger: u_logtype.LoggerBasic{},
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
	}
}
