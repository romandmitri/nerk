package entry

type Type string

const (
	TypeApi Type = "api" // api, cron, consumer
	TypeCli Type = "cli"
)

func (e Type) String() string {
	return string(e)
}

func (e Type) GetInfo() *TypeInfo {
	if info, ok := typeInfoMap[e]; ok {
		return &info
	}
	return nil
}
