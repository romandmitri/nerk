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

func (ll LayerList) EdgeCounter() EdgeCounter {
	ec := EdgeCounter{}
	for _, layer := range ll {
		ec.Merge(layer.Stack.EdgeCounter())
	}
	return ec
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

func (ll LayerList) Last() *Layer {
	length := len(ll)
	if length == 0 {
		return nil
	}
	return ll[length-1]
}

func (ll LayerList) Length() int {
	return len(ll)
}

func (ll LayerList) WeightCounter() WeightCounter {
	wc := WeightCounter{}
	for _, layer := range ll {
		wc.Merge(layer.Stack.WeightCounter())
	}
	return wc
}
