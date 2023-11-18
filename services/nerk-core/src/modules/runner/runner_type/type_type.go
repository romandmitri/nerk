package runner_type

import "nerk-core/src/common/utility/u_color"

type RunnerType string

func (t RunnerType) GetInfo() RunnerTypeInfo {
	if info, ok := runnerTypeInfoMap[t]; ok {
		return info
	}
	return RunnerTypeInfo{
		Type:    t,
		Color:   u_color.ColorGrey,
		Execute: nil,
	}
}

func (t RunnerType) IsValid() bool {
	_, ok := runnerTypeInfoMap[t]
	return ok
}

func (t RunnerType) String() string {
	return string(t)
}
