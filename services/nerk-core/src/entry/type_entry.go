package entry

type Entry string

const (

	// EntryApi is responsible for API, CRON, and Consumer logic.
	EntryApi Entry = "api"
	EntryCli Entry = "cli"
)

func (e Entry) String() string {
	return string(e)
}

func (e Entry) GetInfo() *EntryInfo {
	if info, ok := entryInfoMap[e]; ok {
		return &info
	}
	return nil
}
