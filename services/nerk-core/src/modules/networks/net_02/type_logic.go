package net_02

type Logic interface {
	Init(*Layer)

	ApplyInstance(*Instance)
	BackPropagate()

	Export() ExportLogic

	PrintContent()
	PrintDetails() string

	PumlDetails() string

	Type() LogicType
}
