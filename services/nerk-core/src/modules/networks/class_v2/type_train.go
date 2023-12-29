package class_v2

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_progress"
	"time"
)

// Deprecated: TODO: reidenzon - Move to [network_type] package instead?!
type Train struct {
	TimeStart time.Time

	Epoch *u_progress.Progress

	InstanceTotal int
	Instance      *u_progress.Progress
}

func TrainNew(epoch int, instance int) *Train {
	return &Train{
		TimeStart:     time.Now(),
		Epoch:         u_progress.ProgressNew(epoch),
		InstanceTotal: instance,
	}
}

func (t *Train) EpochIncrement() {
	t.Epoch.Increment()
	t.Instance = u_progress.ProgressNew(t.InstanceTotal)
	t.Instance.IntervalSet(20)
}

func (t *Train) EpochLimitIs() bool {
	return t.Epoch.PartialGet() == t.Epoch.TotalGet()
}

func (t *Train) InstanceIncrement() {
	t.Instance.Increment()
}

func (t *Train) InstanceIntervalIs() bool {
	return t.Instance.IntervalIs()
}

func (t *Train) PrintInterval() {
	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Training... "))
	u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", t.Epoch.CliTo()))
	t.PrintTime()
	u_cli.PrintLn(fmt.Sprintf("↳ Instance %s", t.Instance.CliTo()))
}

func (t *Train) PrintSummary() {
	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Summary..."))
	u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", t.Epoch.CliTo()))
	t.PrintTime()
}

func (t *Train) PrintTime() {
	instancePartial := (t.Epoch.PartialGet()-1)*t.Instance.TotalGet() + t.Instance.PartialGet()
	instanceTotal := t.Epoch.TotalGet() * t.Instance.TotalGet()
	instanceRatio := float64(instancePartial) / float64(instanceTotal)
	timeElapsed := time.Now().Sub(t.TimeStart)
	timeTotal := time.Duration(float64(timeElapsed) / instanceRatio)
	timeRemaining := timeTotal - timeElapsed
	u_cli.PrintLn(fmt.Sprintf("↳ Time..."))
	u_cli.PrintLn(fmt.Sprintf("  ↳ Elapsed [%s]", u_color.CliGreen(timeElapsed.String())))
	u_cli.PrintLn(fmt.Sprintf("  ↳ Remaining [%s]", u_color.CliYellow(timeRemaining.String())))
}
