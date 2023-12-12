package net_02_type

type EdgeList []*Edge

func (el *EdgeList) Append(e *Edge) {
	*el = append(*el, e)
}

func (el EdgeList) Length() int {
	return len(el)
}
