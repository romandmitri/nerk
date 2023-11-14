package u_psql

import (
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_int"
)

func QueryLine(ctx u_ctx.Interface, query string, args ...any) Line {
	lines := queryLineList(ctx, query, args...)
	if len(lines) > 0 {
		return lines[0]
	}
	return ""
}

func QueryLineList(ctx u_ctx.Interface, query string, args ...any) LineList {
	return queryLineList(ctx, query, args...)
}

func QueryLineInt(ctx u_ctx.Interface, query string, args ...any) int {
	line := QueryLine(ctx, query, args...)
	return u_int.StringFrom(line.String())
}

func queryLineList(ctx u_ctx.Interface, query string, args ...any) LineList {
	lines := make(LineList, 0)
	rows, err := getClient().Query(query, args...)
	u_error.Handle(err)
	for rows.Next() {
		var line Line
		err := rows.Scan(&line)
		u_error.Handle(err)
		lines = append(lines, line)
	}
	return lines
}
