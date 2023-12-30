package class_v2

import (
	"bufio"
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_progress"
	"os"
	"time"
)

type Iterator struct {
	In IteratorInstruction

	Network *Network

	TimeStart time.Time

	Epoch    *u_progress.Progress
	Instance *u_progress.Progress
}

type IteratorInstruction struct {
	IsInstancePrint bool
	IsInstanceEnter bool

	IsIntervalPrint bool
	IsIntervalSleep bool
	IsIntervalEnter bool

	IsEpochSleep bool
	IsEpochEnter bool

	LimitEpoch    int
	LimitInstance int
}

func IteratorNew(in IteratorInstruction, network *Network) *Iterator {
	return &Iterator{
		In:        in,
		Network:   network,
		TimeStart: time.Now(),
		Epoch:     u_progress.ProgressNew(in.LimitEpoch),
	}
}

func (i *Iterator) EpochIncrement() {
	i.Epoch.Increment()
	i.Instance = u_progress.ProgressNew(i.Network.InstanceListTrain.Length())
	i.Instance.IntervalSet(20)
}

func (i *Iterator) EpochLimitIs() bool {
	return i.Epoch.PartialGet() == i.Epoch.TotalGet()
}

func (i *Iterator) InstanceIncrement() {
	i.Instance.Increment()
}

func (i *Iterator) InstanceIntervalIs() bool {
	return i.Instance.IntervalIs()
}

func (i *Iterator) PrintInterval() {
	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Training... "))
	u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", i.Epoch.CliTo()))
	i.PrintTime()
	u_cli.PrintLn(fmt.Sprintf("↳ Instance %s", i.Instance.CliTo()))
}

func (i *Iterator) PrintSummary() {
	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Summary..."))
	u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", i.Epoch.CliTo()))
	i.PrintTime()
}

func (i *Iterator) PrintTime() {
	instancePartial := (i.Epoch.PartialGet()-1)*i.Instance.TotalGet() + i.Instance.PartialGet()
	instanceTotal := i.Epoch.TotalGet() * i.Instance.TotalGet()
	instanceRatio := float64(instancePartial) / float64(instanceTotal)
	timeElapsed := time.Now().Sub(i.TimeStart)
	timeTotal := time.Duration(float64(timeElapsed) / instanceRatio)
	timeRemaining := timeTotal - timeElapsed
	u_cli.PrintLn(fmt.Sprintf("↳ Time..."))
	u_cli.PrintLn(fmt.Sprintf("  ↳ Elapsed [%s]", u_color.CliGreen(timeElapsed.String())))
	u_cli.PrintLn(fmt.Sprintf("  ↳ Remaining [%s]", u_color.CliYellow(timeRemaining.String())))
}

func (i *Iterator) WrapEpochEnter() {
	if i.In.IsEpochEnter {
		_, err := bufio.NewReader(os.Stdin).ReadBytes('\n')
		u_error.Handle(err)
	}
}

func (i *Iterator) WrapEpoch() bool {
	i.PrintSummary()
	i.Network.Learner.CliPrint()
	i.Network.Result.Print()
	i.WrapEpochSleep()
	i.WrapEpochEnter()
	return i.EpochLimitIs()
}

func (i *Iterator) WrapEpochSleep() {
	if i.In.IsEpochSleep {
		time.Sleep(time.Millisecond * 1000)
	}
}

func (i *Iterator) WrapInstanceEnter() {
	if i.In.IsInstanceEnter {
		_, err := bufio.NewReader(os.Stdin).ReadBytes('\n')
		u_error.Handle(err)
	}
}

func (i *Iterator) WrapInstancePrint() {
	if i.In.IsInstancePrint {
		i.Network.Print()
	}
}

func (i *Iterator) WrapInterval() {
	if i.InstanceIntervalIs() {
		i.WrapIntervalPrint()
		i.PrintInterval()

		i.Network.LayerInput.InstanceApply.Result.Print()

		i.Network.Result.Print()
		i.Network.ResultReset()

		i.WrapIntervalSleep()
		i.WrapIntervalEnter()
	}
}

func (i *Iterator) WrapIntervalEnter() {
	if i.In.IsIntervalEnter {
		_, err := bufio.NewReader(os.Stdin).ReadBytes('\n')
		u_error.Handle(err)
	}
}

func (i *Iterator) WrapIntervalPrint() {
	if i.In.IsIntervalPrint {
		i.Network.Print()
	}
}

func (i *Iterator) WrapIntervalSleep() {
	if i.In.IsIntervalSleep {
		time.Sleep(time.Millisecond * 100)
	}
}
