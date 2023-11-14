package u_time

import (
	"nerk-core/src/common/utility/u_error"
	"time"
)

type Zone string

const (
	ZoneUTC Zone = "UTC"
)

func (z Zone) Location() *time.Location {
	l, err := time.LoadLocation(z.Name())
	u_error.Handle(err)
	return l
}

func (z Zone) Name() string {
	return z.String()
}

func (z Zone) Parse(f Format, in string) time.Time {
	t, err := time.ParseInLocation(f.String(), in, z.Location())
	u_error.Handle(err)
	return t
}

func (z Zone) Pointer() *Zone {
	return &z
}

func (z *Zone) String() string {
	if z == nil {
		return ""
	}
	return string(*z)
}
