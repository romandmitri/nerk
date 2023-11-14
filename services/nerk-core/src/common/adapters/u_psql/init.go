package u_psql

import (
	"database/sql"
	"fmt"
	_ "github.com/lib/pq"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_future"
)

var fdb = u_future.New(false, func() u_future.FutureValue {
	return getClientLogic()
})

func getClient() *sql.DB {
	db, _ := fdb.Get().(*sql.DB)
	return db
}

func getClientLogic() *sql.DB {
	var psqlInfo = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		config.V.DatabaseHost,
		config.V.DatabasePort,
		config.V.DatabaseUser,
		config.V.DatabasePass,
		config.V.DatabaseName,
	)
	db, err := sql.Open("postgres", psqlInfo)
	u_error.Handle(err)
	err = db.Ping()
	u_error.Handle(err)
	return db
}
