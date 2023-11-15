package network

// https://machinelearningmastery.com/data-learning-and-modeling/

type Instance struct {
	Label    Label
	Features ValueList
}

func InstanceNew(label string) *Instance {
	return &Instance{
		Label:    Label(label),
		Features: ValueList{},
	}
}
