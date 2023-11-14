package u_log

type FormatInfo struct {
	Format Format
	Logger LoggerInterface
}

var formatInfoMap = make(map[Format]FormatInfo)
var formatInfoList = []FormatInfo{
	{
		Format: FormatJson,
		Logger: LoggerBasic{},
	},
	{
		Format: FormatTerm,
		Logger: LoggerTerm{},
	},
}
