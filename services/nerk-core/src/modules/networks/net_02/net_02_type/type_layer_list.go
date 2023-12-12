package net_02_type

import "strings"

type LayerList []*Layer

func (ll *LayerList) Append(in *Layer) {
	if !ll.IsHas(in) {
		*ll = append(*ll, in)
	}
}

func (ll *LayerList) AppendList(inList LayerList) {
	for _, in := range inList {
		ll.Append(in)
	}
}

func (ll LayerList) EdgeCount() int {
	count := 0
	for _, layer := range ll {
		count += layer.Stack.EdgeCount()
	}
	return count
}

func (ll LayerList) GetPumlConnections() string {
	list := make([]string, 0)
	for _, layer := range ll {
		list = append(list, layer.PumlLayerConnections()...)
	}
	return strings.Join(list, "\n") + "\n"
}

func (ll LayerList) GetPumlLayers() string {
	list := make([]string, 0)
	for _, layer := range ll {
		list = append(list, layer.PumlLayer())
	}
	return strings.Join(list, "\n") + "\n"
}

func (ll LayerList) IsHas(in *Layer) bool {
	for _, layer := range ll {
		if layer == in {
			return true
		}
	}
	return false
}

func (ll LayerList) Length() int {
	return len(ll)
}
