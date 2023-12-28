package class_v2

type Edge struct {
	Weight *Weight

	Input  *Node
	Output *Node
}

func (e *Edge) Export() *ExportEdge {
	return &ExportEdge{
		Weight: e.Weight.Guid,
		Input:  e.Input.Guid,
	}
}
