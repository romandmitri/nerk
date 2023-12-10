package diagram

import (
	"nerk-core/src/common/adapters/u_diagram"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_lang"
)

func ApiDiagramSample(ctx *u_ctxtype_api.Context) {

	// language=PUML
	data := u_lang.Translated(`@startuml
title "Diagram: Sample\n{copyright}"

alpha --> bravo

@enduml
`).With(u_lang.Keys{
		"copyright": config.Copyright(),
	})

	svg := u_diagram.ConvertSvg(ctx, []byte(data))
	ctx.ResponseWriteBytes(svg)
}
