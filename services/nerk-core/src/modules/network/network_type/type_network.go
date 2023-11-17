package network_type

type Network struct {
	Name Label

	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	Layers LayerList

	Losser  Losser
	Learner *Learner

	Result *NetworkResult
}

type NewInstruction struct {
	Name    Label
	Losser  Losser
	Learner *Learner
}

func New(in NewInstruction) *Network {
	return &Network{
		Name:    in.Name,
		Losser:  in.Losser,
		Learner: in.Learner,
	}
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
