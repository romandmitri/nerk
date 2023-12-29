package class_v2

import "encoding/json"

type Logic interface {
	Init(*Layer)

	ApplyInstance(*Instance)

	BackPropagateDelta()
	BackPropagateWeight()

	Export() json.RawMessage

	PrintContent()
	PrintDetails() string

	PumlDetails() string

	Type() LogicType
}
