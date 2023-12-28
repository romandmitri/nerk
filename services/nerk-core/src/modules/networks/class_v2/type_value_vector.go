package class_v2

type ValueVector []Value

func (v *ValueVector) Append(in Value) {
	*v = append(*v, in)
}

func (v ValueVector) Length() int {
	return len(v)
}
