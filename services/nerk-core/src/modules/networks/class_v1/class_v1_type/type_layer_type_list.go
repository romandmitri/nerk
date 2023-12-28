package class_v1_type

type LayerTypeList []LayerType

var LayerTypeListCompute = LayerTypeList{
	LayerTypeHidden,
	LayerTypeOutput,
}

func (tl LayerTypeList) IsHas(in LayerType) bool {
	for _, t := range tl {
		if t == in {
			return true
		}
	}
	return false
}
