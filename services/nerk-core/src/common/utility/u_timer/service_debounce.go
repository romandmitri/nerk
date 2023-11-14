package u_timer

import (
	"sync"
	"time"
)

// https://gobyexample.com/timers
// https://github.com/bep/debounce/blob/master/debounce.go

type Debounce struct {
	m     sync.RWMutex
	timer *time.Timer
}

func DebounceNew() *Debounce {
	return &Debounce{}
}

func (d *Debounce) Call(t time.Duration, f func()) {
	d.m.Lock()
	defer d.m.Unlock()

	if d.timer != nil {
		d.timer.Stop()
		d.timer = nil
	}

	d.timer = time.AfterFunc(t, f)
}
