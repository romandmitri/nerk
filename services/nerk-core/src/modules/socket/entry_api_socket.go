package socket

import (
	"github.com/gorilla/websocket"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_api"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_log"
	"nerk-core/src/modules/socket/messagesend_connected"
	"nerk-core/src/modules/socket/messagesend_heartbeat"
	"nerk-core/src/modules/socket/sockettype"
	"net/http"
)

var sm = sockettype.SocketMapNew()
var up = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

func ApiSocket(ctx *u_ctxtype_api.Context) {

	cu := *ctx.CurrentUserGuid()

	ctx.LogNotice("socket.ApiSocket", "Connect...", u_log.Details{
		"cu": cu,
	})

	var err error

	c, err := up.Upgrade(ctx.ResponseWriter, ctx.Request, nil)
	u_error.Handle(err)

	s := sockettype.SocketNew(ctx, c)
	sm.Append(s)
	defer sm.Close(s)

	chQuit := make(chan bool)

	go func() {
		for {
			// TODO: reidenzon - Read incoming messages!
			// TODO: reidenzon - s.KeepAlive()
			m := struct{}{}
			err = c.ReadJSON(&m)
			if err != nil {
				chQuit <- true
			}
		}
	}()

	go func() {
		for {
			select {
			case m := <-s.SendNext():
				isSend := m.IsSend(s)
				ctx.LogInfo("socket.ApiSocket", "Next...", u_log.Details{
					"isSend": isSend,
					"m":      m,
				})
				if isSend {
					mFe := m.FeTo(s)
					ctx.LogDebug("socket.ApiSocket", "Send...", u_log.Details{
						"mFe": mFe,
					})
					err = c.WriteJSON(mFe)
					if err != nil {
						chQuit <- true
					}
					s.KeepAlive()
				}
			}
		}
	}()

	go s.Send(sockettype.MessageSendFromDetails(messagesend_connected.Details{}))

	s.KeepAliveWith(func() sockettype.MessageSend {
		return sockettype.MessageSendFromDetails(messagesend_heartbeat.Details{})
	})

	<-chQuit
}
