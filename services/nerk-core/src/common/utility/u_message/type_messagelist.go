package u_message

import (
	"encoding/json"
	"nerk-core/src/common/utility/u_json"
)

type MessageList []Message

func (ml *MessageList) Append(m Message) {
	*ml = append(*ml, m)
}

func (ml MessageList) FeTo() json.RawMessage {
	return u_json.Encode(ml)
}
