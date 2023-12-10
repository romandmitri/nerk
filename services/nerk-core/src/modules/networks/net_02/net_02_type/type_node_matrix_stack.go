package net_02_type

type NodeMatrixStack []NodeMatrix

type NodeMatrixStackInstruction struct {
	Depth  int
	Matrix NodeMatrixInstruction
}

func NodeMatrixStackNew(in NodeMatrixStackInstruction) NodeMatrixStack {
	ms := make(NodeMatrixStack, in.Depth)
	for d := 0; d < in.Depth; d++ {
		ms[d] = NodeMatrixNew(in.Matrix)
	}
	return ms
}

func (s NodeMatrixStack) Depth() int {
	return len(s)
}

func (s NodeMatrixStack) Height() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Height()
}

func (s NodeMatrixStack) Width() int {
	if s.Depth() == 0 {
		return 0
	}
	return s[0].Width()
}
