package mnist_02

import "encoding/json"

type Logic interface {
	Init(*Layer)

	ApplyInstance(*Instance)
	BackPropagate()

	Export() json.RawMessage

	PrintContent()
	PrintDetails() string

	PumlDetails() string

	Type() LogicType
}
