package runner_type

import "nerk-core/src/common/utility/u_color"

type RunnerTypeInfo struct {
	Type    RunnerType
	Color   u_color.Color
	Execute func(RunnerInstruction)
}

var runnerTypeInfoMap = make(map[RunnerType]RunnerTypeInfo)

func RunnerRegister(info RunnerTypeInfo) {
	runnerTypeInfoMap[info.Type] = info
}
