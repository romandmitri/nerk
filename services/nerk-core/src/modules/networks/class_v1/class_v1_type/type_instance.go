package class_v1_type

// Deprecated: TODO: reidenzon - Rename to [Example] instead?!
// https://machinelearningmastery.com/data-learning-and-modeling/
// https://developers.google.com/machine-learning/glossary#example
type Instance struct {
	Label    Label
	Features ValueList
	Truths   ValueList

	Result *InstanceResult
}

type InstanceNewInstruction struct {
	Label    Label
	Features ValueList
	Truths   ValueList
}

func InstanceNew(in InstanceNewInstruction) *Instance {
	return &Instance{
		Label:    in.Label,
		Features: in.Features,
		Truths:   in.Truths,
	}
}
