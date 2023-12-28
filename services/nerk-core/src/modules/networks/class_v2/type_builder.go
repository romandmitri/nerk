package class_v2

import "nerk-core/src/common/utility/u_ctx"

type Builder interface {
	Build(BuilderInstruction) *Network
	Type() BuilderType
}

type BuilderInstruction struct {
	Ctx    u_ctx.Interface
	Labels LabelList
}
