package net_02_type

type Builder interface {
	Build(NetworkInstruction) *Network
}
