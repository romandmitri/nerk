package mnist_v2

import (
	"encoding/csv"
	"fmt"
	"io"
	"nerk-core/src/common/adapters/u_puml"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_guid"
	"nerk-core/src/modules/network/network_type"
	"nerk-core/src/modules/networks/class_v2"
	"os"
)

const Type network_type.RunnerType = "mnist-v2"

type Runner struct {
	Ctx u_ctx.Interface

	Guid u_guid.GUID

	Builder class_v2.Builder
	Network *class_v2.Network

	IteratorInstruction class_v2.IteratorInstruction
	Iterator            *class_v2.Iterator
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

		//Builder: &Builder03{},
		//Builder: &Builder04{},
		//Builder: &Builder05{},
		Builder: &class_v2.BuilderImport{Path: "2023/12/20231228-2017-3422-8135-b8fea11478bb-0.982100.json"},

		IteratorInstruction: class_v2.IteratorInstruction{
			//IsInstancePrint: true,
			//IsInstanceEnter: true,

			IsIntervalPrint: true,
			//IsIntervalEnter: true,
			//IsIntervalSleep: true,

			//IsEpochEnter: true,
			IsEpochSleep: true,

			LimitEpoch:    40,
			LimitInstance: 60000, // 60000,
		},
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
	r.Network.ExportCli()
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
		instanceList.Append(encoder.Encode(row))
		if r.IteratorInstruction.LimitInstance == len(instanceList) {
			break
		}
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

		//if !instance.Result.IsCorrect {
		//	network.LayerInput.Print()
		//	instance.Result.Print()
		//}
	}

	network.Print()

	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Summary..."))
	r.Network.Result.Print()
}

func (r *Runner) TrainNetwork() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Train...")

	r.Iterator = class_v2.IteratorNew(r.IteratorInstruction, r.Network)

	network := r.Network
	network.Print()

	for {
		r.Iterator.EpochIncrement()
		r.Network.ResultReset()

		for _, instance := range network.InstanceListTrain {
			r.Iterator.InstanceIncrement()

			network.ApplyInstance(instance)
			network.Result.Trained(instance)
			network.BackPropagate(instance)

			r.Iterator.WrapInstancePrint()
			r.Iterator.WrapInstanceEnter()
			r.Iterator.WrapInterval()
		}

		for _, instance := range network.InstanceListTest {
			network.ApplyInstance(instance)
			network.Result.Tested(instance)
		}

		if r.Iterator.WrapEpoch() {
			break
		}

		// TODO: reidenzon - Listen to interrupt to pause/play/export, etc...
		// https://stackoverflow.com/questions/54422309/how-to-catch-keypress-without-enter-in-golang-loop

		network.Learner.Reduce()
	}
}

func (r *Runner) Type() network_type.RunnerType {
	return Type
}
