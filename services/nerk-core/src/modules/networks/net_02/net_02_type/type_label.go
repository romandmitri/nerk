package net_02_type

type Label string

func (l Label) String() string {
	return string(l)
}
