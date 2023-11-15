package network

type Network struct {
	InstanceListTrain InstanceList
	InstanceListTest  InstanceList

	Layers LayerList
}

func New() *Network {
	return &Network{}
}
