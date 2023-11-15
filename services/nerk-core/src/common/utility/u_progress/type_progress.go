package u_progress

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx"
	"sync"
)

type Progress struct {
	m sync.Mutex

	partial int
	total   int
}

func ProgressNew(total int) *Progress {
	return &Progress{
		partial: 0,
		total:   total,
	}
}

func (p *Progress) CliTo() string {
	//p.m.Lock()
	//defer p.m.Unlock()
	return fmt.Sprintf("[%s/%d] %s", u_color.CliCyan(fmt.Sprint(p.partial)), p.total, p.PercentageGet())
}

func (p *Progress) CliToAtInterval(ctx u_ctx.Interface, in int) {
	if p.IsInterval(in) {
		u_cli.PrintLn(p.CliTo())
	}
}

func (p *Progress) Increment() {
	//p.m.Lock()
	p.partial++
	//p.m.Unlock()
}

func (p *Progress) IsInterval(in int) bool {
	//p.m.Lock()
	//defer p.m.Unlock()
	return p.partial%in == 0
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

func (p *Progress) PercentageGet() string {
	//p.m.Lock()
	//defer p.m.Unlock()
	var percentage float64
	if p.total != 0 {
		percentage = float64(p.partial) / float64(p.total)
	}
	return fmt.Sprintf("%.2f%%", percentage*100)
}

func (p *Progress) TotalGet() int {
	return p.total
}
