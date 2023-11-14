package u_psql

import (
	"database/sql"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_log"
)

func QueryRow(ctx u_ctx.Interface, q string, args ...any) *sql.Row {
	ctx.LogInfo("m_psql.QueryRow", "Row...", u_log.Details{})
	logQuery(ctx, q, args...)
	Explain(ctx, q, args...)
	return getClient().QueryRow(q, args...)
}

func QueryRows(ctx u_ctx.Interface, q string, args ...any) *sql.Rows {
	ctx.LogInfo("m_psql.QueryRow", "Rows...", u_log.Details{})
	logQuery(ctx, q, args...)
	Explain(ctx, q, args...)
	rows, err := getClient().Query(q, args...)
	if err != sql.ErrNoRows {
		u_error.Handle(err)
	}
	return rows
}
