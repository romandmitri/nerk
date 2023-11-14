package u_log

import "nerk-core/src/common/utility/u_color"

type LevelInfo struct {
	Level     Level
	Color     u_color.Color
	Verbosity int
}

var levelInfoMap = make(map[Level]LevelInfo)
var levelInfoList = []LevelInfo{
	{
		Level:     LevelDefault,
		Color:     u_color.ColorGrey,
		Verbosity: 0,
	},
	{
		Level:     LevelDebug,
		Color:     u_color.ColorGrey,
		Verbosity: 100,
	},
	{
		Level:     LevelInformation,
		Color:     u_color.ColorBlue,
		Verbosity: 200,
	},
	{
		Level:     LevelNotice,
		Color:     u_color.ColorCyanLight,
		Verbosity: 300,
	},
	{
		Level:     LevelWarning,
		Color:     u_color.ColorYellow,
		Verbosity: 400,
	},
	{
		Level:     LevelError,
		Color:     u_color.ColorRed,
		Verbosity: 500,
	},
}
