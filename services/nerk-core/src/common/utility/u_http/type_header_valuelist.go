package u_http

import "sort"

type HeaderValueList []HeaderValue

func (hl *HeaderValueList) Append(h HeaderValue) {
	*hl = append(*hl, h)
}

func (hl HeaderValueList) Sort() {
	sort.SliceStable(hl, func(i, j int) bool {
		return hl[i].Header < hl[j].Header
	})
}
