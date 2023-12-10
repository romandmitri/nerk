package u_diagram

import (
	"nerk-core/src/common/adapters/u_httpadapter"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_hex"
	"nerk-core/src/common/utility/u_http"
)

type Format string

const (
	FormatPng Format = "png"
	FormatSvg Format = "svg"
)

func (f Format) String() string {
	return string(f)
}

func ConvertPng(ctx u_ctx.Interface, in []byte) []byte {
	return Convert(ctx, in, FormatPng)
}

func ConvertSvg(ctx u_ctx.Interface, in []byte) []byte {
	return Convert(ctx, in, FormatSvg)
}

func Convert(ctx u_ctx.Interface, in []byte, format Format) []byte {
	url := config.V.UrlDiagram + "/plantuml/" + format.String() + "/~h" + u_hex.Encode(in)
	result := u_httpadapter.Request(ctx, u_httpadapter.Instruction{
		Method: u_http.MethodGet,
		Url:    url,
	})
	return result.ResponseBody
}
