package net_02_type

type Logic interface {
	Init(*Layer)
	PumlDetails() string
	Type() LogicType
}
