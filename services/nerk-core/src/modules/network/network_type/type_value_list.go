package network_type

type ValueList []Value

func (vl *ValueList) Append(in Value) {
	*vl = append(*vl, in)
}
