package net_02

type Builder interface {
	Build(NetworkInstruction) *Network
	Export() ExportBuilder
}
