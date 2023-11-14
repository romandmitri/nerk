package u_guid

import (
	"fmt"
	"github.com/google/uuid"
	"nerk-core/src/common/config"
	"time"
)

type GUID string

func Min() GUID {
	return "00000000-0000-0000-0000-000000000000"
}

func Max() GUID {
	return "99999999-9999-9999-9999-999999999999"
}

func New() GUID {
	t := time.Now()

	t1 := t.Format("20060102150405")                         // 14
	t2 := fmt.Sprintf("%d%s", t.Nanosecond(), "000000")[0:6] // 6
	h := config.V.Hostname[0:6]                              // 6
	s := uuid.New().String()[0:6]                            // 6

	g1 := t1 + t2 + h + s
	g2 := GUID(g1[0:8] + "-" + g1[8:12] + "-" + g1[12:16] + "-" + g1[16:20] + "-" + g1[20:])

	if len(g2) != 36 {
		panic(g2)
	}

	return g2
}

func NewShort() GUID {
	return GUID(uuid.New().String()[0:6])
}

func (g GUID) Pointer() *GUID {
	return &g
}

func (g GUID) String() string {
	return string(g)
}
