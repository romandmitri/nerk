package sockettype

import (
	"github.com/gorilla/websocket"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_timer"
	"time"
)

type Socket struct {
	Ctx  *u_ctxtype_api.Context
	Conn *websocket.Conn

	//User *user_table.User

	Heartbeat         *u_timer.Debounce
	HeartbeatCallback func() MessageSend

	chSend chan MessageSend
}

func SocketNew(ctx *u_ctxtype_api.Context, conn *websocket.Conn) *Socket {
	s := &Socket{
		Ctx:    ctx,
		Conn:   conn,
		chSend: make(chan MessageSend),
	}
	//s.User = s.Ctx.CurrentUser()
	return s
}

func (s *Socket) KeepAlive() {
	if s.Heartbeat == nil {
		return
	}
	if s.HeartbeatCallback == nil {
		return
	}
	// NOTE: CloudFlare closes connection if no message is sent for 100s, so we must keep alive with a heartbeat!
	// https://developers.cloudflare.com/support/troubleshooting/cloudflare-errors/troubleshooting-cloudflare-5xx-errors/#error-524-a-timeout-occurred
	s.Heartbeat.Call(time.Second*60, func() {
		m := s.HeartbeatCallback()
		go s.Send(m)
	})
}

func (s *Socket) KeepAliveWith(f func() MessageSend) {
	s.HeartbeatCallback = f
	s.Heartbeat = u_timer.DebounceNew()
	s.KeepAlive()

}

func (s *Socket) Send(m MessageSend) {
	s.chSend <- m
}

func (s *Socket) SendNext() chan MessageSend {
	return s.chSend
}
