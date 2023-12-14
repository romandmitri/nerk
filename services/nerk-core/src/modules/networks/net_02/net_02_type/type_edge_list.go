package net_02_type

import "nerk-core/src/common/utility/u_cli"

type EdgeList []*Edge

func (el *EdgeList) Append(e *Edge) {
	*el = append(*el, e)
}

func (el EdgeList) Length() int {
	return len(el)
}

func (el EdgeList) PrintWeights() {
	u_cli.PrintOut(" <= [ ")
	count := 0
	limit := 96
	for _, edge := range el {
		if count >= limit {
			u_cli.PrintOut("...")
			break
		}
		u_cli.PrintOut(edge.Weight.CliPixel())
		count++
	}
	u_cli.PrintEnd(" ]")
}
