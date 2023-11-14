package u_time

import (
	"nerk-core/src/common/utility/u_int"
	"time"
)

// HourMinute in HH:MM format.
// "08:00" means 8AM from start of day.
// "21:00" means 9PM from start of day.
type HourMinute string

func (hm *HourMinute) Duration() time.Duration {
	if hm == nil {
		return time.Duration(0)
	}
	s := hm.String()
	dHour := time.Duration(u_int.StringFrom(s[0:2]))
	dMinute := time.Duration(u_int.StringFrom(s[3:5]))
	return time.Hour*dHour + time.Minute*dMinute
}

func (hm HourMinute) Pointer() *HourMinute {
	return &hm
}

func (hm HourMinute) String() string {
	if len(hm) < 5 {
		return "00:00"
	}
	return string(hm[0:5])
}

func (hm HourMinute) Since(in HourMinute) time.Duration {
	return hm.Time().Sub(in.Time())
}

func (hm HourMinute) Time() time.Time {
	tzFrom := ZoneUTC
	tzTo := ZoneUTC
	tNow := time.Now().In(tzFrom.Location())
	t1 := tzFrom.Parse("2006-01-02"+"15:04", tNow.Format("2006-01-02")+hm.String()).In(tzTo.Location())
	return t1
}
