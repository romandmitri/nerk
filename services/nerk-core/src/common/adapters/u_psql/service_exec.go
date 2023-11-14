package u_psql

import (
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
)

func Exec(ctx u_ctx.Interface, q string, args ...any) {
	logQuery(ctx, q, args...)
	_, err := getClient().Exec(q, args...)
	u_error.Handle(err)
}
