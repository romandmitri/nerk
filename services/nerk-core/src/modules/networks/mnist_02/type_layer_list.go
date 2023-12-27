package mnist_02

import (
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_guid"
	"strings"
)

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

func (ll LayerList) EdgeMap() EdgeMap {
	ec := EdgeMap{}
	for _, layer := range ll {
		ec.Merge(layer.Stack.EdgeMap())
	}
	return ec
}

func (ll LayerList) Export() ExportLayerList {
	list := ExportLayerList{}
	for _, layer := range ll {
		list.Append(&ExportLayer{
			Guid: layer.Guid,
			Name: layer.Name,

			LogicType: layer.Logic.Type(),
			Logic:     layer.Logic.Export(),

			Inputs: layer.Inputs.GuidList(),
		})
	}
	return list
}

func (ll LayerList) GuidList() u_guid.GUIDList {
	list := u_guid.GUIDList{}
	for _, layer := range ll {
		list.Append(layer.Guid)
	}
	return list
}

func (ll LayerList) PumlConnections() string {
	list := make([]string, 0)
	for _, layer := range ll {
		list = append(list, layer.PumlLayerConnections()...)
	}
	return strings.Join(list, "\n") + "\n"
}

func (ll LayerList) PumpLayers() string {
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

func (ll LayerList) Print() {
	u_cli.PrintLn("")
	u_cli.PrintLn("Layers...")
	for _, layer := range ll {
		layer.Print()
	}
}
