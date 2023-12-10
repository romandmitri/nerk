package u_ctxtype_api

import (
	"encoding/json"
	"io/ioutil"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_http"
	"nerk-core/src/common/utility/u_int"
	"nerk-core/src/common/utility/u_json"
	"nerk-core/src/common/utility/u_lang"
	"nerk-core/src/common/utility/u_log"
	"nerk-core/src/common/utility/u_message"
	"net/http"
)

// Context implements u_ctx.Interface interface.
type Context struct {
	CtxBoot *u_ctxtype_boot.Context
	core    *u_ctxtype.Core

	Request     *http.Request
	RequestBody *[]byte

	Response       Response
	ResponseWriter http.ResponseWriter

	RouteName u_ctxtype.RouteName

	Session *Session
	//SessionUser *user_table.User
}

type ContextInstruction struct {
	CtxBoot        *u_ctxtype_boot.Context
	Logger         u_log.LoggerInterface
	Request        *http.Request
	ResponseWriter http.ResponseWriter
	RouteName      u_ctxtype.RouteName
}

func ContextNew(in ContextInstruction) *Context {
	return &Context{
		CtxBoot: in.CtxBoot,
		core: u_ctxtype.CoreNew(u_ctxtype.CoreInstruction{
			Logger: in.Logger,
		}),
		Request:        in.Request,
		Response:       ResponseNew(),
		ResponseWriter: in.ResponseWriter,
		RouteName:      in.RouteName,
	}
}

func ContextNewTest() *Context {
	return ContextNew(ContextInstruction{
		CtxBoot: u_ctxtype_boot.ContextNewTest(),
		Logger:  u_log.LoggerNull{},
	})
}

//func (ctx *Context) AuditTo() *audit_type.Context {
//	return &audit_type.Context{
//		Entry:      Entry.Pointer(),
//		RouteName:  &ctx.RouteName,
//		ApiRequest: u_http.RequestFromRequest(ctx.Request).Pointer(),
//		User:       ctx.AuditToUser(),
//	}
//}
//
//func (ctx *Context) AuditToUser() *audit_type.ContextUser {
//	u := ctx.CurrentUser()
//	if u == nil {
//		return nil
//	}
//	return &audit_type.ContextUser{
//		Guid: u.Guid,
//		Name: u_string.Default(u.Details.Name, ""),
//	}
//}

func (ctx *Context) Cancel() {
	ctx.core.Cancel()
}

//func (ctx *Context) CurrentUser() *user_table.User {
//	if ctx.SessionUser != nil {
//		return ctx.SessionUser
//	}
//	if g := ctx.CurrentUserGuid(); g != nil {
//		ctx.SessionUser = user_table.GetByGuid(ctx, *g)
//	}
//	return ctx.SessionUser
//}

func (ctx *Context) CurrentUserGuid() *u_guid.GUID {
	if ctx.Session == nil {
		return nil
	}
	return ctx.Session.GetUserGuid()
}

func (ctx *Context) Done() <-chan struct{} {
	return ctx.core.Done()
}

func (ctx *Context) EntryGet() u_ctxtype.Entry {
	return Entry
}

func (ctx *Context) Fail(m string) {
	ctx.Response.Code = http.StatusBadRequest
	ctx.Response.Messages.Append(u_message.Message{
		Content: m,
		Display: u_message.DisplayPassive,
		Status:  u_message.StatusError,
	})
}

func (ctx *Context) Language() u_lang.Language {
	return u_lang.LanguageFromString(ctx.RequestHeader(u_http.HeaderAcceptLanguage))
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

func (ctx *Context) MessageSuccess(m string) {
	ctx.Response.Messages.Append(u_message.Message{
		Content: m,
		Display: u_message.DisplaySilent,
		Status:  u_message.StatusSuccess,
	})
}

func (ctx *Context) RequestBodyData() []byte {
	if ctx.Request != nil {
		if ctx.RequestBody == nil {
			requestBody, err := ioutil.ReadAll(ctx.Request.Body)
			u_error.Handle(err)
			ctx.RequestBody = &requestBody
		}
	}
	return *ctx.RequestBody
}

func CtxRequestBodyDecode[Type any](ctx *Context, target Type) Type {
	ctx.RequestBodyDecode(&target)
	return target
}

// Deprecated: TODO: reidenzon - Use CtxRequestBodyDecode instead!
func (ctx *Context) RequestBodyDecode(target any) {
	if ctx.Request != nil {
		requestBody := ctx.RequestBodyData()
		err := u_json.DecodeWithError(requestBody, target)
		if err != nil {
			ctx.Fail("Could NOT decode!")
			ctx.LogError("u_ctxtype_api.RequestBodyDecode", "...decode?!", u_log.Details{
				"requestBody": string(requestBody),
				"err":         err,
			})
		}
	}
}

func (ctx *Context) RequestHeader(h u_http.Header) string {
	return ctx.Request.Header.Get(h.String())
}

func (ctx *Context) RequestValueInt(key string) *int {
	if values, ok := ctx.Request.URL.Query()[key]; ok && len(values) == 1 {
		n := u_int.StringFrom(values[0])
		return &n
	}
	return nil
}

func (ctx *Context) RequestValueString(key string) *string {
	if values, ok := ctx.Request.URL.Query()[key]; ok && len(values) == 1 {
		return &values[0]
	}
	return nil
}

func (ctx *Context) RequestValueStringList(key string) *[]string {
	if values, ok := ctx.Request.URL.Query()[key]; ok {
		return &values
	}
	return nil
}

func (ctx *Context) ResponseHeader(h u_http.Header, v string) {
	ctx.ResponseWriter.Header().Set(h.String(), v)
}

func (ctx *Context) ResponseFeTo() json.RawMessage {
	return ctx.Response.FeTo()
}

func (ctx *Context) ResponseWrite(in string) {
	ctx.ResponseWriteBytes([]byte(in))
}

func (ctx *Context) ResponseWriteBytes(in []byte) {
	_, err := ctx.ResponseWriter.Write(in)
	u_error.Handle(err)
}

func (ctx *Context) SessionSet(s Session) {
	ctx.Session = s.Pointer()
	// TODO: reidenzon - Do NOT send response session, responses will be cached publicly on CDN!
	//ctx.Response.ApiSession = ctx.ApiSession
}
