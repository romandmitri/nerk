package mnist_02

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"nerk-core/src/common/adapters/u_storage"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/common/utility/u_progress"
	"nerk-core/src/modules/network/network_type"
	"os"
	"time"
)

const Type network_type.Type = "mnist_02"

type Runner struct {
	Ctx u_ctx.Interface

	Network *Network

	// Runtime.
	ProgressEpoch    *u_progress.Progress
	ProgressInstance *u_progress.Progress

	// Parameters.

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

func Register() {
	network_type.RunnerRegister(network_type.TypeInfo{
		Type:   Type,
		Color:  u_color.ColorMagentaLight,
		Runner: RunnerNew,
	})
}

func RunnerNew(ctx u_ctx.Interface) network_type.Runner {
	runner := &Runner{
		Ctx: ctx,

		//IsInstancePrint: true,
		//IsInstanceEnter: true,

		IsIntervalPrint: true,
		//IsIntervalEnter: true,
		//IsIntervalSleep: true,

		//IsEpochEnter: true,
		IsEpochSleep: true,

		LimitEpoch:    2,
		LimitInstance: 10000, // 60000,
	}
	runner.GenerateNetwork()
	return runner
}

func (r *Runner) Execute() {
	//r.RunTrain()
	r.RunTest()
}

func (r *Runner) RunTrain() {
	r.GenerateNetwork()
	r.LoadInstanceListTrain()
	r.LoadInstanceListTest()
	r.TrainNetwork()
	r.Export()
}

func (r *Runner) RunTest() {
	r.GenerateNetwork()
	r.LoadInstanceListTest()
	r.TestNetwork()
}

func (r *Runner) Export() {
	u_cli.PrintLn("")
	u_cli.Print("Exporting... ")
	file := u_storage.Write(u_storage.WriteInstruction{
		Data:     r.Network.Export(),
		MimeType: u_mime.MimeTypeApplicationJson,
		Suffix:   fmt.Sprintf("-%f", r.Network.Result.Test.Percentage()),
	})
	u_cli.PrintEndOk()
	u_cli.PrintLn(fmt.Sprintf("↳ File... size[%s] key[%s]",
		file.Size.Cli(),
		file.PathKey.Cli(),
	))
	u_cli.PrintLn(fmt.Sprintf("↳ File... host[%s]",
		file.PathHost.Cli(),
	))
}

func (r *Runner) GenerateNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Network...")
	r.Network = NetworkNew(NetworkInstruction{
		Ctx: r.Ctx,
	})
	u_cli.PrintEndOk()
}

func (r *Runner) LoadInstanceList(label string, limit int, path string) InstanceList {

	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("Reading... [%s]... ", u_color.CliCyan(label)))

	instanceList := InstanceList{}

	var err error

	f, err := os.Open(path)
	u_error.Handle(err)
	defer f.Close()

	csvReader := csv.NewReader(f)
	_, err = csvReader.Read() // skip header
	u_error.Handle(err)

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		u_error.Handle(err)
		if limit > 0 && len(instanceList) == limit {
			break
		}
		instanceList.Append(&Instance{
			Label:  Label(row[0]),
			Values: ValueMatrixNew(28, 28, row[1:], 1.0/255),
		})
	}

	u_cli.PrintOut(fmt.Sprintf("[%s]... ", instanceList.CliLength()))
	u_cli.PrintEndOk()

	return instanceList
}

func (r *Runner) LoadInstanceListTest() {
	r.Network.InstanceListTest = r.LoadInstanceList("test", r.LimitInstance, config.V.AppRoot+"/tmp/mnist_test.csv")
}

func (r *Runner) LoadInstanceListTrain() {
	r.Network.InstanceListTrain = r.LoadInstanceList("train", r.LimitInstance, config.V.AppRoot+"/tmp/mnist_train.csv")
}

func (r *Runner) PumlDiagram() string {
	return r.Network.PumlDiagram()
}

func (r *Runner) TestNetwork() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Test...")

	network := r.Network
	network.Print()

	r.Network.ResultReset()

	for _, instance := range network.InstanceListTest {
		network.ApplyInstance(instance)
		network.Result.Tested(instance)
	}

	network.Print()

	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Summary..."))
	r.Network.Result.Print()
}

func (r *Runner) TrainNetwork() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Train...")

	network := r.Network
	r.ProgressEpoch = u_progress.ProgressNew(r.LimitEpoch)

	network.Print()

	for {
		r.ProgressEpoch.Increment()

		r.ProgressInstance = u_progress.ProgressNew(network.InstanceListTrain.Length())
		r.ProgressInstance.IntervalSet(20)

		r.Network.ResultReset()

		for _, instance := range network.InstanceListTrain {
			r.ProgressInstance.Increment()

			network.ApplyInstance(instance)
			network.Result.Trained(instance)
			network.BackPropagate(instance)

			r.WrapPrint(r.IsInstancePrint)
			r.WrapEnter(r.IsInstanceEnter)

			r.TrainNetworkPrintInterval(instance)
		}

		for _, instance := range network.InstanceListTest {
			network.ApplyInstance(instance)
			network.Result.Tested(instance)
		}

		r.TrainNetworkPrintEpoch()

		r.WrapSleep(r.IsEpochSleep, time.Millisecond*1000)
		r.WrapEnter(r.IsEpochEnter)

		if r.ProgressEpoch.PartialGet() == r.LimitEpoch {
			break
		}

		// TODO: reidenzon - Listen to interrupt to pause/play/export, etc...

		network.Learner.Reduce()
	}
}

func (r *Runner) TrainNetworkPrintInterval(instance *Instance) {
	if r.ProgressInstance.IntervalIs() {

		r.WrapPrint(r.IsIntervalPrint)

		u_cli.PrintLn("")
		u_cli.PrintLn(fmt.Sprintf("Training... "))
		u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", r.ProgressEpoch.CliTo()))
		u_cli.PrintLn(fmt.Sprintf("↳ Instance %s", r.ProgressInstance.CliTo()))
		instance.Result.Print()
		r.Network.Result.Print()

		r.Network.ResultReset()

		r.WrapSleep(r.IsIntervalSleep, time.Millisecond*100)
		r.WrapEnter(r.IsIntervalEnter)
	}
}

func (r *Runner) TrainNetworkPrintEpoch() {
	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Summary..."))
	u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", r.ProgressEpoch.CliTo()))
	r.Network.Learner.CliPrint()
	r.Network.Result.Print()

}

func (r *Runner) WrapPrint(is bool) {
	if is {
		r.Network.Print()
	}
}

func (r *Runner) WrapSleep(is bool, duration time.Duration) {
	if is {
		time.Sleep(duration)
	}
}

func (r *Runner) WrapEnter(is bool) {
	if is {
		bufio.NewReader(os.Stdin).ReadBytes('\n')
	}
}
