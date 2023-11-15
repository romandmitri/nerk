package network

import "nerk-core/src/modules/network/network_type"

// https://machinelearningmastery.com/data-learning-and-modeling/

type Instance struct {
	Label    Label
	Features network_type.ValueList
	Truths   network_type.ValueList
}

type InstanceNewInstruction struct {
	Label    Label
	Features network_type.ValueList
	Truths   network_type.ValueList
}

func InstanceNew(in InstanceNewInstruction) *Instance {
	return &Instance{
		Label:    in.Label,
		Features: in.Features,
		Truths:   in.Truths,
	}
}
