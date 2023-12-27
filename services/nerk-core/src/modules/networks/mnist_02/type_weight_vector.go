package mnist_02

type WeightVector []*Weight

func (v *WeightVector) Append(in *Weight) {
	*v = append(*v, in)
}

func (v WeightVector) Export() ExportWeightVector {
	vector := ExportWeightVector{}
	for _, weight := range v {
		vector.Append(weight.Guid)
	}
	return vector
}
