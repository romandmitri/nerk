package u_license

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
)

// ManagerType is type of Package Manager a Service uses.
type ManagerType string

const (
	ManagerTypeGo   ManagerType = "go"
	ManagerTypeNode ManagerType = "node"
)

func (t ManagerType) GetCliColor() string {
	return u_color.CliColor(t.GetInfo().Color, t.String())
}

func (t ManagerType) GetInfo() ProviderTypeInfo {
	if info, ok := providerTypeInfoMap[t]; ok {
		return info
	}
	return ProviderTypeInfo{
		Type: t,
	}
}

func (t ManagerType) GetProcessor(ctx *u_ctxtype_cli.Context, s Service) Processor {
	return t.GetInfo().New(ctx, s)
}

func (t ManagerType) String() string {
	return string(t)
}
