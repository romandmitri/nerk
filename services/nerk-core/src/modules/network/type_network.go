package network

type Network struct {
	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	Layers LayerList
}

func New() *Network {
	return &Network{}
}

// ApplyInstance starts forward propagation with specified Instance example.
func (n *Network) ApplyInstance(in *Instance) {
	n.Layers.ApplyInstance(in)
}
