package u_log

import "nerk-core/src/common/utility/u_color"

type Level string

const (
	LevelDefault     Level = "default"
	LevelDebug       Level = "debug"
	LevelInformation Level = "info"
	LevelNotice      Level = "notice"
	LevelWarning     Level = "warning"
	LevelError       Level = "error"
)

func (l Level) GetInfo() LevelInfo {
	if info, ok := levelInfoMap[l]; ok {
		return info
	}
	return LevelInfo{
		Level:     l,
		Color:     u_color.ColorRedLight,
		Verbosity: 0,
	}
}

func (l Level) IsHigherOrEqual(in Level) bool {
	return l.GetInfo().Verbosity >= in.GetInfo().Verbosity
}

func (l Level) IsLower(in Level) bool {
	return l.GetInfo().Verbosity < in.GetInfo().Verbosity
}

func (l Level) String() string {
	return string(l)
}
