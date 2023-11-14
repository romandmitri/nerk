package entry

import (
	"math/rand"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_boot"
	"nerk-core/src/common/utility/u_log"
	"time"
)

func Boot() {
	rand.Seed(time.Now().UnixNano())

	ctxBoot := u_ctxtype_boot.ContextNew(u_ctxtype_boot.ContextInstruction{
		Logger: u_log.Format(config.V.LogFormat).GetInfo().Logger,
	})

	ctxBoot.Log(u_log.LogInstruction{
		Level:    u_log.LevelNotice,
		Location: "entry.Boot",
		Logic:    "Booting...",
		Details: u_log.Details{
			"appEntry":     config.V.AppEntry,
			"appRoot":      config.V.AppRoot,
			"logIsSync":    config.V.LogIsSync,
			"logVerbosity": config.V.LogVerbosity,
		},
	})

	info := Entry(config.V.AppEntry).GetInfo()
	if info == nil {
		ctxBoot.Log(u_log.LogInstruction{
			Level:    u_log.LevelError,
			Location: "entry.Boot",
			Logic:    "...info?!",
			Details: u_log.Details{
				"appEntry": config.V.AppEntry,
			},
		})
		return
	}

	info.Start(ctxBoot)
}
