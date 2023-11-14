package u_psql

import (
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_log"
	"strings"
)

func logQuery(ctx u_ctx.Interface, q string, args ...any) {
	ctx.LogNotice("m_psql.logQuery", "Query...", u_log.Details{
		"statement": Statement{
			Query:     q,
			QueryArgs: args,
		},
	})
}

func Explain(ctx u_ctx.Interface, q string, args ...any) {
	if !config.V.DebugIsDatabaseExplain {
		return
	}

	if strings.HasPrefix(q, "SHOW") || strings.HasPrefix(q, "EXPLAIN") {
		return
	}

	analysisLines := queryLineList(ctx, "EXPLAIN ANALYZE "+q, args...)
	analysisScans := make(LineList, 0)
	for _, line := range analysisLines {
		if strings.Contains(line.String(), "Seq Scan") {
			analysisScans.Append(line)
		}
	}

	if len(analysisScans) > 0 {
		ctx.LogError("m_psql.Explain", "Analysis...", u_log.Details{
			"a": analysisLines,
		})
	} else {
		ctx.LogNotice("m_psql.Explain", "Analysis...", u_log.Details{
			"a": analysisLines,
		})
	}
}
