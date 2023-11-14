package u_ctxtype

import (
	"context"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_log"
	"time"
)

// Core should be a member of every u_ctx.Interface implementer.
type Core struct {
	ctx       context.Context
	ctxCancel context.CancelFunc

	Guid      u_guid.GUID
	TimeStart time.Time

	logger u_log.LoggerInterface
}

type CoreInstruction struct {
	Logger u_log.LoggerInterface
}

func CoreNew(in CoreInstruction) *Core {
	ctx, cancel := context.WithCancel(context.Background())
	return &Core{
		ctx:       ctx,
		ctxCancel: cancel,
		Guid:      u_guid.New(),
		TimeStart: time.Now(),
		logger:    in.Logger,
	}
}

func (c *Core) Cancel() {
	c.ctxCancel()
}

func (c *Core) Done() <-chan struct{} {
	return c.ctx.Done()
}

func (c *Core) Log(in u_log.LogInstruction) {
	c.logger.Log(in)
}
