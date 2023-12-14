package u_progress

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"sync"
)

type Progress struct {
	m sync.Mutex

	partial int
	total   int

	interval int
}

func ProgressNew(total int) *Progress {
	return &Progress{
		partial:  0,
		total:    total,
		interval: 1,
	}
}

func (p *Progress) CliTo() string {
	//p.m.Lock()
	//defer p.m.Unlock()
	return fmt.Sprintf("[%s/%d] %s",
		u_color.CliCyan(fmt.Sprint(p.partial)),
		p.total,
		p.PercentageString(),
	)
}

func (p *Progress) CliToAtInterval() {
	if p.IntervalIs() {
		u_cli.PrintLn(p.CliTo())
	}
}

func (p *Progress) Increment() {
	//p.m.Lock()
	p.partial++
	//p.m.Unlock()
}

func (p *Progress) IntervalIs() bool {
	//p.m.Lock()
	//defer p.m.Unlock()
	return p.partial%p.interval == 0
}

func (p *Progress) IntervalSet(in int) {
	p.interval = p.total / in
}

func (p *Progress) PartialSet(in int) {
	//p.m.Lock()
	p.partial = in
	//p.m.Unlock()
}

func (p *Progress) PartialGet() int {
	//p.m.Lock()
	//defer p.m.Unlock()
	return p.partial
}

func (p *Progress) Percentage() float64 {
	if p.total == 0 {
		return 0
	}
	return float64(p.partial) / float64(p.total)
}

func (p *Progress) PercentageColor() u_color.Color {
	per := p.Percentage()
	if per < .1 {
		return u_color.ColorRed
	} else if per < .8 {
		return u_color.ColorYellow
	} else if per < .95 {
		return u_color.ColorGreen
	}
	return u_color.ColorGreenLight
}

func (p *Progress) PercentageString() string {
	//p.m.Lock()
	//defer p.m.Unlock()
	return u_color.CliColor(p.PercentageColor(), fmt.Sprintf("%.2f%%", p.Percentage()*100))
}

func (p *Progress) TotalGet() int {
	return p.total
}

func (p *Progress) TotalIncrement() {
	p.total++
}
