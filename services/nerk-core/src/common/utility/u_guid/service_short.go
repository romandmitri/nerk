package u_guid

import (
	"github.com/google/uuid"
)

var shortMap = make(map[GUID]bool)

func NewShort() GUID {
	s := GUID(uuid.New().String()[0:6])
	if _, ok := shortMap[s]; ok {
		//u_error.Throw(fmt.Sprintf("GUID already taken [%s]", s))
		return NewShort()
	}
	shortMap[s] = true
	return s
}
