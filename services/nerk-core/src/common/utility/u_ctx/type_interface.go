package u_ctx

import (
	"nerk-core/src/common/utility/u_log"
	"nerk-core/src/modules/audit/audit_type"
)

type Interface interface {
	AuditTo() *audit_type.Context

	Cancel()
	Done() <-chan struct{}

	Log(u_log.LogInstruction)
	LogDebug(u_log.Location, u_log.Logic, u_log.Details)
	LogInfo(u_log.Location, u_log.Logic, u_log.Details)
	LogNotice(u_log.Location, u_log.Logic, u_log.Details)
	LogWarning(u_log.Location, u_log.Logic, u_log.Details)
	LogError(u_log.Location, u_log.Logic, u_log.Details)

	LogPointList() u_log.PointList
}
