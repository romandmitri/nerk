package u_log

type Format string

const (
	FormatJson Format = "json"
	FormatTerm Format = "term"
)

func (f Format) GetInfo() FormatInfo {
	if info, ok := formatInfoMap[f]; ok {
		return info
	}
	return FormatInfo{
		Format: f,
		Logger: LoggerBasic{},
	}
}
