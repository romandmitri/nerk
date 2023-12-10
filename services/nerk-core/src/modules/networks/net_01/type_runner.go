package net_01

import (
	"encoding/csv"
	"fmt"
	"io"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_ctx"
	"nerk-core/src/common/utility/u_ctx/u_ctxtype_cli"
	"nerk-core/src/common/utility/u_error"
	"nerk-core/src/common/utility/u_progress"
	"nerk-core/src/modules/network/network_type"
	"nerk-core/src/modules/networks/net_01/net_01_file"
	"nerk-core/src/modules/networks/net_01/net_01_type"
	"os"
)

const Type network_type.Type = "net_01"

type Runner struct {
	Ctx u_ctx.Interface

	Network *net_01_type.Network

	LimitEpoch int

	Labels net_01_type.LabelList

	Learner *net_01_type.Learner
	Losser  net_01_type.Losser

	EncoderFeatures *net_01_type.EncoderFeatures
	EncoderTruths   *net_01_type.EncoderTruths

	ExportResult *net_01_file.ExportResult
}

func Register() {
	network_type.RunnerRegister(network_type.TypeInfo{
		Type:    Type,
		Color:   u_color.ColorMagenta,
		Execute: Execute,
	})
}

func Execute(in network_type.RunnerInstruction) {

	ctx := in.Ctx

	isTrain := false
	isTest := false

	if ctx, ok := ctx.(*u_ctxtype_cli.Context); ok {
		isTrain = ctx.GetArgKeyBool("isTrain")
		isTest = ctx.GetArgKeyBool("isTest")
	}

	runner := &Runner{
		Ctx:             in.Ctx,
		LimitEpoch:      40,
		Labels:          net_01_type.LabelListNew(10),
		Learner:         net_01_type.LearnerNew(0.01, .98),
		Losser:          &net_01_type.LosserL2{},
		EncoderFeatures: &net_01_type.EncoderFeatures{},
		EncoderTruths:   &net_01_type.EncoderTruths{},
	}

	if isTrain {
		runner.RunTrain()
	}
	if isTest {
		runner.RunTest()
	}
}

func (r *Runner) RunTrain() {
	r.GenerateNetwork()
	r.GenerateNetworkLayers()
	r.ReadInstancesTrain()
	r.ReadInstancesTest()
	r.TrainNetwork()
	r.TestNetwork()
	r.ExportFile()
}

func (r *Runner) RunTest() {
	r.GenerateNetwork()
	r.ReadInstancesTest()
	r.ImportNetworkFile("2023/12/20231203-1605-5036-0832-c73a42234de1-0.972483.json")
	r.TestNetwork()
}

func (r *Runner) GenerateNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Network... ")
	r.Network = net_01_type.NetworkNew(net_01_type.NetworkInstruction{
		Name:    "MNIST",
		Losser:  r.Losser,
		Learner: r.Learner,
	})
	u_cli.PrintEndOk()
}

func (r *Runner) ReadInstancesTrain() {
	u_cli.PrintLn("")
	u_cli.Print("Reading, train... ")
	r.Network.InstanceListTrain = r.ReadDatasetIntoInstanceList(config.V.AppRoot + "/tmp/mnist_train.csv")
	u_cli.PrintOut(fmt.Sprintf("[%s]", r.Network.InstanceListTrain.CliLength()))
	u_cli.PrintEndOk()
}

func (r *Runner) ReadInstancesTest() {
	u_cli.PrintLn("")
	u_cli.Print("Reading, test... ")
	r.Network.InstanceListTest = r.ReadDatasetIntoInstanceList(config.V.AppRoot + "/tmp/mnist_test.csv")
	u_cli.PrintOut(fmt.Sprintf("[%s]", r.Network.InstanceListTest.CliLength()))
	u_cli.PrintEndOk()
}

func (r *Runner) ReadDatasetIntoInstanceList(path string) net_01_type.InstanceList {
	// https://gosamples.dev/read-csv/

	instanceList := net_01_type.InstanceList{}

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
		label := net_01_type.Label(row[0])
		instanceList.Append(net_01_type.InstanceNew(net_01_type.InstanceNewInstruction{
			Label:    label,
			Features: r.EncoderFeatures.Encode(row[1:]),
			Truths:   r.EncoderTruths.Encode(r.Labels, label),
		}))
	}

	return instanceList
}

func (r *Runner) GenerateNetworkLayers() {
	u_cli.PrintLn("")
	u_cli.Print("Layers, generate... ")

	inputLabels := net_01_type.LabelList{}
	for x := 1; x <= 28; x++ {
		for y := 1; y <= 28; y++ {
			inputLabels.Append(net_01_type.Label(fmt.Sprintf("%dx%d", x, y)))
		}
	}

	r.Network.Layers = net_01_type.LayerListNew(net_01_type.LayerListNewInstruction{
		Network:       r.Network,
		InputFeatures: inputLabels,
		HiddenNeurons: []int{20},
		//HiddenActivator: &network_type.ActivatorRelu{},
		HiddenActivator: &net_01_type.ActivatorSigmoid{},
		//HiddenActivator: &network_type.ActivatorTanh{},
		OutputLabels: r.Labels,
		//OutputActivator: &network_type.ActivatorSigmoid{},
		OutputActivator: &net_01_type.ActivatorSoftmax{},
	})
	u_cli.PrintEndOk()
	r.Network.Layers.CliPrint()
}

func (r *Runner) ImportNetworkFile(path string) {
	u_cli.PrintLn("")
	u_cli.Print("Layers, import...")

	net_01_file.Import(net_01_file.ImportInstruction{
		Ctx:          r.Ctx,
		Network:      r.Network,
		PathRelative: path,
	})

	u_cli.PrintEndOk()
	r.Network.Layers.CliPrint()
}

func (r *Runner) TrainNetwork() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Train... ")

	network := r.Network
	pEpoch := u_progress.ProgressNew(r.LimitEpoch)

	for {
		// https://developers.google.com/machine-learning/glossary#epoch
		// https://youtu.be/9RN2Wr8xvro?si=bs9EgU3-Eqb42Hr_&t=430
		pEpoch.Increment()

		pInstance := u_progress.ProgressNew(len(network.InstanceListTrain))
		pInstanceInterval := pInstance.TotalGet() / 10

		r.Network.ResultTrain = net_01_type.NetworkResultNew("train")
		r.Network.ResultTest = net_01_type.NetworkResultNew("test")

		for _, instance := range network.InstanceListTrain {
			pInstance.Increment()

			network.ApplyInstance(instance)
			network.ApplyInstanceResultTrain(instance)
			network.BackPropagate()

			if !pInstance.IsInterval(pInstanceInterval) {
				continue
			}

			u_cli.PrintLn("")
			u_cli.PrintLn(fmt.Sprintf("Training... "))
			u_cli.PrintLn(fmt.Sprintf("↳ Epoch %s", pEpoch.CliTo()))
			u_cli.PrintLn(fmt.Sprintf("↳ Instance %s", pInstance.CliTo()))
			network.Learner.CliPrint()

			r.Network.Layers.CliPrint()
			instance.Result.CliPrint()
			r.Network.ResultTrain.CliPrint()

			// TODO: reidenzon - Add input parse to pause/execute...
			//time.Sleep(time.Millisecond * 100)
			//bufio.NewReader(os.Stdin).ReadBytes('\n')
		}

		network.Learner.AfterEpoch()

		for _, instance := range r.Network.InstanceListTest {
			r.Network.ApplyInstance(instance)
			r.Network.ApplyInstanceResultTest(instance)
		}

		u_cli.PrintLn("")
		u_cli.PrintLn(fmt.Sprintf("Epoch... %s", pEpoch.CliTo()))
		r.Network.ResultTrain.CliPrint()
		r.Network.ResultTest.CliPrint()

		if pEpoch.PartialGet() == r.LimitEpoch {
			break
		}
	}
}

func (r *Runner) TestNetwork() {
	u_cli.PrintLn("")
	u_cli.Print("Test... ")

	pInstance := u_progress.ProgressNew(len(r.Network.InstanceListTest))
	pInstanceInterval := pInstance.TotalGet() / 10

	r.Network.ResultTest = net_01_type.NetworkResultNew("test")

	for _, instance := range r.Network.InstanceListTest {
		pInstance.Increment()

		r.Network.ApplyInstance(instance)
		r.Network.ApplyInstanceResultTest(instance)

		if !pInstance.IsInterval(pInstanceInterval) {
			continue
		}

		u_cli.PrintLn("")
		u_cli.PrintLn(fmt.Sprintf("Testing... "))
		u_cli.PrintLn(fmt.Sprintf("↳ Instance %s", pInstance.CliTo()))

		r.Network.Layers.CliPrint()
		instance.Result.CliPrint()

		//time.Sleep(time.Millisecond * 100)
	}

	u_cli.PrintLn("")
	u_cli.PrintLn(fmt.Sprintf("Testing... "))
	r.Network.ResultTest.CliPrint()
}

func (r *Runner) ExportFile() {
	u_cli.PrintLn("")
	u_cli.Print("Exporting... ")
	r.ExportResult = net_01_file.Export(net_01_file.ExportInstruction{
		Network: r.Network,
	})
	u_cli.PrintEndOk()
	u_cli.PrintLn(fmt.Sprintf("↳ File... path[%s]",
		u_color.CliGreen(r.ExportResult.File.Absolute),
	))
}
