package cifar10_v1

import (
	"bufio"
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

const Type network_type.RunnerType = "cifar10-v1"

type Runner struct {
	Ctx u_ctx.Interface

	Guid u_guid.GUID

	Labels  class_v2.LabelList
	Builder class_v2.Builder
	Network *class_v2.Network

	IteratorInstruction class_v2.IteratorInstruction
	Iterator            *class_v2.Iterator
}

func Register() {
	network_type.RunnerRegister(network_type.TypeInfo{
		Type:   Type,
		Color:  u_color.ColorCyan,
		Runner: RunnerNew,
	})
}

func RunnerNew(ctx u_ctx.Interface) network_type.Runner {
	labelList := class_v2.LabelList{
		"airplane",
		"automobile",
		"bird",
		"cat",
		"deer",
		"dog",
		"frog",
		"horse",
		"ship",
		"truck",
	}
	runner := &Runner{
		Ctx: ctx,

		Guid: u_guid.NewShort(),

		Labels: labelList,

		//Builder: &Builder01{},
		//Builder: &Builder02{},
		Builder: &Builder03{},

		IteratorInstruction: class_v2.IteratorInstruction{
			//IsInstancePrint: true,
			//IsInstanceEnter: true,

			IsIntervalPrint: true,
			//IsIntervalEnter: true,
			//IsIntervalSleep: true,

			//IsEpochEnter: true,
			IsEpochSleep: true,

			LimitEpoch:    100,
			LimitInstance: 10000, // 10000,
		},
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
	r.Network.ExportCli()
}

func (r *Runner) GenerateNetwork() {
	r.Network = r.Builder.Build(class_v2.BuilderInstruction{
		Ctx:    r.Ctx,
		Labels: r.Labels,
	})
}

func (r *Runner) LoadInstanceList(inLabel string, path string) class_v2.InstanceList {

	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("Reading... [%s]... ", u_color.CliCyan(inLabel)))

	instanceList := class_v2.InstanceList{}

	var err error

	f, err := os.Open(path)
	u_error.Handle(err)
	defer f.Close()

	// https://stackoverflow.com/questions/61528083/processing-a-file-byte-by-byte-in-go
	byteReader := bufio.NewReader(f)

	encoder := &EncoderBinary{
		Labels: r.Labels,
		Width:  32,
		Height: 32,
	}

	for {
		// https://www.cs.toronto.edu/~kriz/cifar.html

		label, err := byteReader.ReadByte() // label
		if err == io.EOF {
			break
		}
		u_error.Handle(err)

		red := make([]byte, 1024)
		_, err = io.ReadFull(byteReader, red)
		u_error.Handle(err)

		green := make([]byte, 1024)
		_, err = io.ReadFull(byteReader, green)
		u_error.Handle(err)

		blue := make([]byte, 1024)
		_, err = io.ReadFull(byteReader, blue)
		u_error.Handle(err)

		instanceList.Append(encoder.Encode(label, red, green, blue))

		if r.IteratorInstruction.LimitInstance == len(instanceList) {
			break
		}
	}

	u_cli.PrintOut(fmt.Sprintf("[%s]... ", instanceList.CliLength()))
	u_cli.PrintEndOk()

	return instanceList
}

func (r *Runner) LoadInstanceListTest() {
	r.Network.InstanceListTest.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/bin/test_batch.bin"))
	//r.Network.InstanceListTest.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/csv/test.csv"))
}

func (r *Runner) LoadInstanceListTrain() {
	r.Network.InstanceListTrain.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/bin/data_batch_1.bin"))
	r.Network.InstanceListTrain.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/bin/data_batch_2.bin"))
	r.Network.InstanceListTrain.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/bin/data_batch_3.bin"))
	r.Network.InstanceListTrain.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/bin/data_batch_4.bin"))
	r.Network.InstanceListTrain.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/bin/data_batch_5.bin"))
	//r.Network.InstanceListTest.AppendList(r.LoadInstanceList("test", config.V.AppRoot+"/tmp/cifar10/csv/train.csv"))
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

		network.Learner.Reduce()
	}
}

func (r *Runner) Type() network_type.RunnerType {
	return Type
}
