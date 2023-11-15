package network

type Network struct {
	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	Layers LayerList
}

func New() *Network {
	return &Network{}
}

// Apply starts forward propagation with specified Instance example.
func (n *Network) Apply(in *Instance) {
	n.Layers.Apply(in)
}
