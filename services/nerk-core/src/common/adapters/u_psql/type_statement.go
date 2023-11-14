package u_psql

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_log"
)

type Statement struct {
	Query     string
	QueryArgs []interface{}
}

func (s Statement) LogTerm(color u_color.Color) string {
	// c := m_color.CliColorFunc(color)
	return u_log.Details{
		"1/query": s.Query,
		"2/args":  s.QueryArgs,
	}.LogTerm(u_color.ColorYellow)
}
