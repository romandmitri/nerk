package exp01

import (
	"encoding/csv"
	"fmt"
	"io"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_float"
	"nerk-core/src/common/utility/u_int"
	"nerk-core/src/common/utility/u_progress"
	"nerk-core/src/modules/network"
	"os"
)

type Runner struct {
	Ctx u_ctx.Interface

	Network *network.Network

	DatasetLimit *int
}

func RunnerNew(ctx u_ctx.Interface) *Runner {
	return &Runner{
		Ctx: ctx,

		DatasetLimit: u_int.Pointer(1000),
	}
}

func (r *Runner) Run() {
	r.GenerateNetwork()
	r.GenerateNetworkInstances()
	r.GenerateNetworkLayers()

	r.TrainNetwork()
	r.TestNetwork()
}

func (r *Runner) GenerateNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Network... ")
	r.Network = network.New()
	u_cli.PrintEndOk()
}

func (r *Runner) GenerateNetworkInstances() {
	u_cli.PrintLn("")
	u_cli.Print("Reading... ")
	r.Network.InstanceListTrain = r.ReadDatasetIntoInstanceList(config.V.AppRoot + "/tmp/mnist_train.csv")
	r.Network.InstanceListTest = r.ReadDatasetIntoInstanceList(config.V.AppRoot + "/tmp/mnist_test.csv")
	u_cli.PrintEndOk()
	u_cli.PrintLn(fmt.Sprintf("  ↳ train[%s]", r.Network.InstanceListTrain.CliLength()))
	u_cli.PrintLn(fmt.Sprintf("  ↳ test[%s]", r.Network.InstanceListTest.CliLength()))
}

func (r *Runner) ReadDatasetIntoInstanceList(path string) network.InstanceList {
	// https://gosamples.dev/read-csv/

	instanceList := network.InstanceList{}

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
		instance := network.InstanceNew(row[0])
		for _, field := range row[1:] {
			v := network.ValueNew(u_float.StringFrom(field) / 255)
			instance.Features.Append(v)
		}
		instanceList.Append(instance)
		if r.DatasetLimit != nil && len(instanceList) >= *r.DatasetLimit {
			break
		}
	}

	return instanceList
}

func (r *Runner) GenerateNetworkLayers() {
	u_cli.PrintLn("")
	u_cli.Print("Layers... ")

	inputLabels := make(network.LabelList, 0, 28*28)
	for x := 1; x <= 28; x++ {
		for y := 1; y <= 28; y++ {
			inputLabels.Append(network.Label(fmt.Sprintf("%dx%d", x, y)))
		}
	}

	r.Network.Layers = network.LayerListNew(network.LayerListNewInstruction{
		InputFeatures:       inputLabels,
		NumberHiddenNeurons: []int{20},
		OutputLabels:        network.LabelListNew(10),
	})
	u_cli.PrintEndOk()
	r.Network.Layers.CliPrint()
}

func (r *Runner) TrainNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Train... ")

	progress := u_progress.ProgressNew(len(r.Network.InstanceListTrain))
	progressInterval := progress.TotalGet() / 10

	// TODO: reidenzon - Run train loop more than once!
	// https://youtu.be/9RN2Wr8xvro?si=bs9EgU3-Eqb42Hr_&t=430
	for _, instance := range r.Network.InstanceListTrain {
		progress.Increment()
		progress.CliToAtInterval(progressInterval)

		r.Network.Apply(instance)
		// TODO: reidenzon - Determine loss... then do backpropagation.

		if progress.IsInterval(progressInterval) {
			r.Network.Layers.CliPrint()
		}
	}
}

func (r *Runner) TestNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Test... ")
	u_cli.PrintEndMissing()
}
