package network

type Network struct {
	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	Layers LayerList

	Losser Losser

	Result *Result

	Learner *Learner
}

func New() *Network {
	return &Network{}
}

// ApplyInstance starts forward propagation with specified Instance example.
func (n *Network) ApplyInstance(in *Instance) {
	n.Layers.ApplyInstance(in)
}

func (n *Network) ComputeResult() {
	n.Result = ResultNew(ResultNewInstruction{
		Network: n,
	})
}

func (n *Network) BackPropagate() {
	layerOutput := n.Layers.GetLayer(LayerTypeOutput)
	layerOutput.BackPropagate()
}
