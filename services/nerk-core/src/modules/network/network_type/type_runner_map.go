package network_type

import "nerk-core/src/common/utility/u_ctx"

type RunnerMap map[RunnerType]Runner

func (m RunnerMap) Append(in Runner) {
	m[in.Type()] = in
}

func (m RunnerMap) GetGenerate(ctx u_ctx.Interface, in RunnerType) Runner {
	if r, ok := m[in]; ok {
		return r
	}
	r := in.Info().Runner(ctx)
	m.Append(r)
	return r
}
