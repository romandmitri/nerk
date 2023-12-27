package mnist_01_type

type Network struct {
	Name Label

	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	Layers LayerList

	Losser  Losser
	Learner *Learner

	ResultTrain *NetworkResult
	ResultTest  *NetworkResult
}

type NetworkInstruction struct {
	Name    Label
	Losser  Losser
	Learner *Learner
}

func NetworkNew(in NetworkInstruction) *Network {
	return &Network{
		Name:    in.Name,
		Losser:  in.Losser,
		Learner: in.Learner,
	}
}

func (n *Network) ApplyInstance(in *Instance) {
	n.Layers.ApplyInstance(in)
	in.Result = InstanceResultNew(n)
}

func (n *Network) ApplyInstanceResultTrain(in *Instance) {
	n.ResultTrain.Increment(in.Result.IsCorrect)
}

func (n *Network) ApplyInstanceResultTest(in *Instance) {
	n.ResultTest.Increment(in.Result.IsCorrect)
}

func (n *Network) BackPropagate() {
	n.Layers.GetLayer(LayerTypeOutput).BackPropagate()
}
