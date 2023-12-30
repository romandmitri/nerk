package class_v2

import (
	"encoding/json"
	"nerk-core/src/common/utility/u_color"
)

type LogicTypeInfo struct {
	Type   LogicType
	Color  u_color.Color
	Import func(*Layer, json.RawMessage) Logic
}

var logicTypeInfoMap = make(map[LogicType]LogicTypeInfo)

func LogicRegister(info LogicTypeInfo) {
	logicTypeInfoMap[info.Type] = info
}

func init() {
	LogicRegisterConvolution()
	LogicRegisterDense()
	LogicRegisterEmpty()
	LogicRegisterInputImage()
	LogicRegisterPoolAverageGlobal()
	LogicRegisterPoolMax()
	LogicRegisterTruthImage()
	LogicRegisterTruthLabel()
}
