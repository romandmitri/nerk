package socket

import (
	"nerk-core/src/modules/socket/sockettype"
)

func Send(d sockettype.MessageSendDetails) {
	m := sockettype.MessageSendFromDetails(d)
	sm.Send(m)
}
