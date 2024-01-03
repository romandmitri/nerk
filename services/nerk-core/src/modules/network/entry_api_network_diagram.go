package network

import (
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_lang"
	"nerk-core/src/modules/network/network_type"
)

func ApiNetworkDiagram(ctx *u_ctxtype_api.Context) {

	inType := ctx.RequestValueString("runner")
	if inType == nil {
		ctx.Fail("Missing [runner] key!")
		return
	}

	runnerType := network_type.RunnerType(*inType)
	runner := Runner(ctx, runnerType)

	// language=PUML
	out := u_lang.Translated(`@startuml

title "Network\n{copyright}"

'left to right direction
'skinparam monochrome reverse

{diagram}

@enduml
`).With(u_lang.Keys{
		"copyright": config.Copyright(),
		"diagram":   runner.PumlDiagram(),
	})

	svg := u_puml.Convert(ctx, out)
	ctx.ResponseWriteBytes(svg)
}
