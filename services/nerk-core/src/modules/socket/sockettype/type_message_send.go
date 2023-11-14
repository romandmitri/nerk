package sockettype

import (
	"nerk-core/src/common/utility/u_guid"
	"time"
)

type MessageSend struct {
	Guid    u_guid.GUID
	Time    time.Time
	Type    MessageSendType
	Details MessageSendDetails
}

type MessageSendFe struct {
	Guid    u_guid.GUID          `json:"guid"`
	Time    time.Time            `json:"time"`
	Type    MessageSendType      `json:"type"`
	Details MessageSendDetailsFe `json:"details"`
}

func MessageSendFromDetails(d MessageSendDetails) MessageSend {
	return MessageSend{
		Guid:    u_guid.New(),
		Time:    time.Now(),
		Type:    d.TypeGet(),
		Details: d,
	}
}

func (m MessageSend) FeTo(s *Socket) MessageSendFe {
	return MessageSendFe{
		Guid:    m.Guid,
		Time:    m.Time,
		Type:    m.Type,
		Details: m.Details.FeTo(s),
	}
}

func (m MessageSend) IsSend(s *Socket) bool {
	return m.Details.IsSend(s)
}
