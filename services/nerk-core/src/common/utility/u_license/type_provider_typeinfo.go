package u_license

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
)

type ProviderTypeInfoList []ProviderTypeInfo
type ProviderTypeInfo struct {
	Type  ManagerType
	Color u_color.Color
	New   func(*u_ctxtype_cli.Context, Service) Processor
}

var providerTypeInfoMap = make(map[ManagerType]ProviderTypeInfo)
var providerTypeInfoList = ProviderTypeInfoList{
	{
		Type:  ManagerTypeGo,
		Color: u_color.ColorBlue,
		New: func(ctx *u_ctxtype_cli.Context, s Service) Processor {
			return &ProcessorGo{
				Ctx:     ctx,
				Service: s,
			}
		},
	},
	{
		Type:  ManagerTypeNode,
		Color: u_color.ColorGreen,
		New: func(ctx *u_ctxtype_cli.Context, s Service) Processor {
			return &ProcessorNode{
				Ctx:           ctx,
				SourceService: s,
			}
		},
	},
}
