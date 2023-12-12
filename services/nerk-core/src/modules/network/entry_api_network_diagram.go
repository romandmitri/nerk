package network

import (
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_lang"
	"nerk-core/src/modules/networks/net_02/net_02_type"
)

func ApiNetworkDiagram(ctx *u_ctxtype_api.Context) {

	// TODO: reidenzon - Make this abstract via [network_type.Type] value.
	n := net_02_type.NetworkNew(net_02_type.NetworkInstruction{
		Ctx: ctx,
	})

	out := u_lang.Translated(`@startuml
title "Network\n{copyright}"

{diagram}

@enduml
`).With(u_lang.Keys{
		"copyright": config.Copyright(),
		"diagram":   n.PumlDiagram(),
	})

	svg := u_puml.Convert(ctx, out)
	ctx.ResponseWriteBytes(svg)
}
