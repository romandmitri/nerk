package net_02

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_progress"
	"nerk-core/src/modules/network/network_type"
	"nerk-core/src/modules/networks/net_02/net_02_type"
	"os"
	"time"
)

const Type network_type.Type = "net_02"

type Runner struct {
	Ctx u_ctx.Interface

	Network *net_02_type.Network

	// Parameters.

	IsEnter bool

	IsInterval      bool
	IsIntervalSleep bool
	IsIntervalEnter bool

	IsEpochSleep bool

	LimitEpoch    int
	LimitInstance int
}

func Register() {
	network_type.RunnerRegister(network_type.TypeInfo{
		Type:    Type,
		Color:   u_color.ColorMagentaLight,
		Execute: Execute,
	})
}

func Execute(in network_type.RunnerInstruction) {

	//ctx := in.Ctx
	//if ctx, ok := ctx.(*u_ctxtype_cli.Context); ok {}

	runner := &Runner{
		Ctx: in.Ctx,

		//IsEnter: true,
		//IsInterval:      true,
		//IsIntervalSleep: true,
		//IsIntervalEnter: true,

		//IsEpochSleep: true,

		LimitEpoch:    40,
		LimitInstance: 60000,
	}

	runner.RunTrain()
	//runner.RunTest()
}

func (r *Runner) RunTrain() {
	r.GenerateNetwork()
	//r.ImportNetwork()
	r.LoadInstanceListTrain()
	r.LoadInstanceListTest()
	r.TrainNetwork()
	//r.TestNetwork()
	// r.ExportNetwork()
}

func (r *Runner) GenerateNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Network...")
	r.Network = net_02_type.NetworkNew(net_02_type.NetworkInstruction{
		Ctx: r.Ctx,
	})
	u_cli.PrintEndOk()
}

func (r *Runner) LoadInstanceList(label string, limit int, path string) net_02_type.InstanceList {

	u_cli.PrintLn("")
	u_cli.Print(fmt.Sprintf("Reading... [%s]... ", u_color.CliCyan(label)))

	instanceList := net_02_type.InstanceList{}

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
		instanceList.Append(&net_02_type.Instance{
			Label:  net_02_type.Label(row[0]),
			Values: net_02_type.ValueMatrixNew(28, 28, row[1:], 1.0/255),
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

func (r *Runner) TrainNetwork() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Train...")

	network := r.Network
	pEpoch := u_progress.ProgressNew(r.LimitEpoch)

	for {
		pEpoch.Increment()

		pInstance := u_progress.ProgressNew(network.InstanceListTrain.Length())
		pInstanceInterval := pInstance.TotalGet() / 10

		r.Network.ResultReset()

		for _, instance := range network.InstanceListTrain {
			pInstance.Increment()

			network.ApplyInstance(instance)
			network.Result.Trained(instance)
			network.BackPropagate(instance)

			if r.IsEnter {
				network.Print()
				bufio.NewReader(os.Stdin).ReadBytes('\n')
			}

			if pInstance.IsInterval(pInstanceInterval) {

				if r.IsInterval {
					network.Print()
				}

				u_cli.PrintLn("")
				u_cli.PrintLn(fmt.Sprintf("Training... "))
				u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", pEpoch.CliTo()))
				network.Result.Print()
				u_cli.PrintLn(fmt.Sprintf("↳ Instance %s", pInstance.CliTo()))
				instance.Result.Print()

				if r.IsIntervalSleep {
					time.Sleep(time.Millisecond * 100)
				}

				if r.IsIntervalEnter {
					bufio.NewReader(os.Stdin).ReadBytes('\n')
				}
			}
		}

		for _, instance := range network.InstanceListTest {
			network.ApplyInstance(instance)
			network.Result.Tested(instance)
		}

		u_cli.PrintLn("")
		u_cli.PrintLn(fmt.Sprintf("Summary..."))
		u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", pEpoch.CliTo()))
		network.Learner.CliPrint()
		network.Result.Print()

		if r.IsEpochSleep {
			time.Sleep(time.Millisecond * 400)
		}

		if pEpoch.PartialGet() == r.LimitEpoch {
			break
		}
	}
}
