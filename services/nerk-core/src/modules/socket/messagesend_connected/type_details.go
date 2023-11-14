package messagesend_connected

import (
	"nerk-core/src/modules/socket/sockettype"
)

const Type sockettype.MessageSendType = "connected"

type Details struct {
}

func (d Details) FeTo(s *sockettype.Socket) sockettype.MessageSendDetailsFe {
	return d
}

func (d Details) IsSend(s *sockettype.Socket) bool {
	return true
}

func (d Details) TypeGet() sockettype.MessageSendType {
	return Type
}
