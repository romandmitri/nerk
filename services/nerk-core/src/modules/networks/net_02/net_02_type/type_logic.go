package net_02_type

type Logic interface {
	Init(*Layer)

	ApplyInstance(*Instance)
	BackPropagate()

	PrintContent()
	PrintDetails() string

	PumlDetails() string

	Type() LogicType
}
