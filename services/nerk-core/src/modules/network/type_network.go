package network

type Network struct {
	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	Layers LayerList

	Losser Losser

	Learner *Learner
}

func New() *Network {
	return &Network{}
}

// ApplyInstance starts forward propagation with specified Instance example.
func (n *Network) ApplyInstance(in *Instance) {
	n.Layers.ApplyInstance(in)
	in.Result = InstanceResultNew(InstanceResultNewInstruction{
		Network: n,
	})
}

func (n *Network) BackPropagate() {
	n.Layers.GetLayer(LayerTypeOutput).BackPropagate()
}
