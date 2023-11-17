package exp01

import (
	"encoding/csv"
	"fmt"
	"io"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_int"
	"nerk-core/src/common/utility/u_progress"
	"nerk-core/src/modules/network"
	"os"
	"time"
)

type Runner struct {
	Ctx u_ctx.Interface

	Network *network.Network

	InstanceLimit *int

	Labels network.LabelList

	EncoderFeatures *EncoderFeatures
	EncoderTruths   *EncoderTruths
}

func RunnerNew(ctx u_ctx.Interface) *Runner {
	return &Runner{
		Ctx: ctx,

		//InstanceLimit: u_int.Pointer(1000),
		InstanceLimit: u_int.Pointer(10000),
		//InstanceLimit: u_int.Pointer(60000),

		Labels: network.LabelListNew(10),

		EncoderFeatures: &EncoderFeatures{},
		EncoderTruths:   &EncoderTruths{},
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
	r.Network.Losser = &network.LosserL2{}
	r.Network.Learner = network.LearnerNew()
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
		label := network.Label(row[0])
		instanceList.Append(network.InstanceNew(network.InstanceNewInstruction{
			Label:    label,
			Features: r.EncoderFeatures.Encode(row[1:]),
			Truths:   r.EncoderTruths.Encode(r.Labels, label),
		}))
		if r.InstanceLimit != nil && len(instanceList) >= *r.InstanceLimit {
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
		Network:       r.Network,
		InputFeatures: inputLabels,
		HiddenNeurons: []int{20},
		//HiddenActivator: &network.ActivatorRelu{},
		HiddenActivator: &network.ActivatorSigmoid{},
		OutputLabels:    r.Labels,
		OutputActivator: &network.ActivatorSigmoid{},
	})
	u_cli.PrintEndOk()
	r.Network.Layers.CliPrint()
}

func (r *Runner) TrainNetwork() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Train... ")

	progress := u_progress.ProgressNew(len(r.Network.InstanceListTrain))
	progressInterval := progress.TotalGet() / 100

	// TODO: reidenzon - Run train loop more than once! Use [epoch] keyword.
	// https://developers.google.com/machine-learning/glossary#epoch
	// https://youtu.be/9RN2Wr8xvro?si=bs9EgU3-Eqb42Hr_&t=430
	for _, instance := range r.Network.InstanceListTrain {
		progress.Increment()

		r.Network.ApplyInstance(instance)
		r.Network.ComputeResult()
		r.Network.BackPropagate()

		if !progress.IsInterval(progressInterval) {
			continue
		}

		u_cli.PrintLn("")
		u_cli.PrintLn(fmt.Sprintf("Instance..."))
		u_cli.PrintLn(fmt.Sprintf("  ↳ %s", progress.CliTo()))

		r.Network.Layers.CliPrint()
		r.Network.Result.CliPrint()

		// TODO: reidenzon - Add input parse to pause/execute...
		time.Sleep(time.Millisecond * 100)
		//bufio.NewReader(os.Stdin).ReadBytes('\n')
	}
}

func (r *Runner) TestNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Test... ")
	u_cli.PrintEndMissing()
}
