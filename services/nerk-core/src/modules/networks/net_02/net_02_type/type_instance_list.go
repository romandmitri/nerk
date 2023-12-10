package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type InstanceList []*Instance

func (il *InstanceList) Append(in *Instance) {
	*il = append(*il, in)
}

func (il InstanceList) CliLength() string {
	return u_color.CliYellow(fmt.Sprintf("%d", len(il)))
}

func (il InstanceList) Length() int {
	return len(il)
}
