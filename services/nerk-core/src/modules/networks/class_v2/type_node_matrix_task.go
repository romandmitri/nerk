package class_v2

type NodeMatrixTaskComputeValues struct {
	Matrix NodeMatrix
}

func (t *NodeMatrixTaskComputeValues) Execute() {
	for _, vector := range t.Matrix {
		for _, node := range vector {
			node.Value = 0
			for _, edge := range node.Inputs {
				node.Value += edge.Weight.Value * edge.Input.Value
			}
		}
	}
}
