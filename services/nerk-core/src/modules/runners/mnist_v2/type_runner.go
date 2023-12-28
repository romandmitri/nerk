package mnist_v2

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/adapters/u_storage"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/common/utility/u_mime"
	"nerk-core/src/common/utility/u_progress"
	"nerk-core/src/modules/network/network_type"
	"nerk-core/src/modules/networks/class_v2"
	"os"
	"time"
)

const Type network_type.RunnerType = "mnist-v2"

type Runner struct {
	Ctx u_ctx.Interface

	Guid u_guid.GUID

	Builder class_v2.Builder
	Network *class_v2.Network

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
		Color:  u_color.ColorBlue,
		Runner: RunnerNew,
	})
}

func RunnerNew(ctx u_ctx.Interface) network_type.Runner {
	runner := &Runner{
		Ctx: ctx,

		Guid: u_guid.NewShort(),

		//Builder: &Builder04{},
		Builder: &class_v2.BuilderImport{Path: "2023/12/20231226-2155-0639-6122-31306b2c5fd6-0.980200.json"},

		//IsInstancePrint: true,
		//IsInstanceEnter: true,

		IsIntervalPrint: true,
		//IsIntervalEnter: true,
		//IsIntervalSleep: true,

		//IsEpochEnter: true,
		IsEpochSleep: true,

		LimitEpoch:    10,
		LimitInstance: 60000, // 60000,
	}
	runner.GenerateNetwork()
	return runner
}

func (r *Runner) Execute() {
	r.RunTrain()
	//r.RunTest()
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
	r.Network = r.Builder.Build(class_v2.BuilderInstruction{
		Ctx: r.Ctx,
	})
}

func (r *Runner) LoadInstanceList(label string, path string) class_v2.InstanceList {

	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("Reading... [%s]... ", u_color.CliCyan(label)))

	instanceList := class_v2.InstanceList{}

	var err error

	f, err := os.Open(path)
	u_error.Handle(err)
	defer f.Close()

	csvReader := csv.NewReader(f)
	_, err = csvReader.Read() // skip header
	u_error.Handle(err)

	encoder := &EncoderCsv{Width: 28, Height: 28}

	for {
		row, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		u_error.Handle(err)
		if r.LimitInstance > 0 && len(instanceList) == r.LimitInstance {
			break
		}
		instanceList.Append(encoder.Encode(row))
	}

	u_cli.PrintOut(fmt.Sprintf("[%s]... ", instanceList.CliLength()))
	u_cli.PrintEndOk()

	return instanceList
}

func (r *Runner) LoadInstanceListTest() {
	r.Network.InstanceListTest = r.LoadInstanceList("test", config.V.AppRoot+"/tmp/mnist/test.csv")
}

func (r *Runner) LoadInstanceListTrain() {
	r.Network.InstanceListTrain = r.LoadInstanceList("train", config.V.AppRoot+"/tmp/mnist/train.csv")
}

func (r *Runner) PumlDiagram() string {
	out := ""
	out += r.Network.PumlDiagram()
	out += r.PumlDiagramRunner()
	return out
}

func (r *Runner) PumlDiagramRunner() string {
	return fmt.Sprintf(`
rectangle %s [
**Runner**
==
type: %s
]
%s ..> %s
`,
		r.PumlId(),
		r.Type().Puml(),
		r.PumlId(),
		r.Network.PumlId(),
	)
}

func (r *Runner) PumlId() u_puml.Id {
	return u_puml.IdNew(r.Guid.String())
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

		if !instance.Result.IsCorrect {
			network.LayerInput.Print()
			instance.Result.Print()
		}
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

func (r *Runner) TrainNetworkPrintInterval(instance *class_v2.Instance) {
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

func (r *Runner) Type() network_type.RunnerType {
	return Type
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
