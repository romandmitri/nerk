package network

import (
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_lang"
	"nerk-core/src/modules/networks/mnist_02"
)

func ApiNetworkDiagram(ctx *u_ctxtype_api.Context) {

	runnerType := mnist_02.Type
	runnerInfo := runnerType.Info()
	runner := runnerInfo.Runner(ctx)

	out := u_lang.Translated(`@startuml
title "Network\n{copyright}"

{diagram}

@enduml
`).With(u_lang.Keys{
		"copyright": config.Copyright(),
		"diagram":   runner.PumlDiagram(),
	})

	svg := u_puml.Convert(ctx, out)
	ctx.ResponseWriteBytes(svg)
}
