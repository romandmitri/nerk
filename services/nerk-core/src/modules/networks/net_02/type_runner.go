package net_02

import (
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/modules/network/network_type"
)

const Type network_type.Type = "net_02"

type Runner struct{}

func Register() {
	network_type.RunnerRegister(network_type.TypeInfo{
		Type:    Type,
		Color:   u_color.ColorMagentaLight,
		Execute: Execute,
	})
}

func Execute(in network_type.RunnerInstruction) {
	// TODO: reidenzon - Do something!
}
