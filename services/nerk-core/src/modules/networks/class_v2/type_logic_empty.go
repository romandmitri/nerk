package class_v2

import (
	"encoding/json"
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_json"
)

const LogicTypeEmpty LogicType = "empty"

func LogicRegisterEmpty() {
	LogicRegister(LogicTypeInfo{
		Type:  LogicTypeEmpty,
		Color: u_color.ColorGrey,
	})
}

type LogicEmpty struct {
}

func (l *LogicEmpty) Init(in *Layer) {

}

func (l *LogicEmpty) ApplyInstance(in *Instance) {

}

func (l *LogicEmpty) BackPropagateDelta() {

}

func (l *LogicEmpty) Export() json.RawMessage {
	return u_json.Encode(nil)
}

func (l *LogicEmpty) PrintContent() {

}

func (l *LogicEmpty) PrintDetails() string {
	return fmt.Sprintf("")
}

func (l *LogicEmpty) PumlDetails() string {
	return ""
}

func (l *LogicEmpty) Type() LogicType {
	return LogicTypeEmpty
}
