package u_http

import (
	"net/http"

	"nerk-core/src/common/utility/u_color"
)

type Method string

type methodInfo struct {
	Type  Method
	Color u_color.Color
}

const (
	MethodDelete Method = http.MethodDelete
	MethodGet    Method = http.MethodGet
	MethodPatch  Method = http.MethodPatch
	MethodPost   Method = http.MethodPost
	MethodPut    Method = http.MethodPut
)

var methodInfoMap = make(map[Method]methodInfo)
var methodInfoList = []methodInfo{
	{
		Type:  MethodDelete,
		Color: u_color.ColorRed,
	},
	{
		Type:  MethodGet,
		Color: u_color.ColorGreen,
	},
	{
		Type:  MethodPatch,
		Color: u_color.ColorYellow,
	},
	{
		Type:  MethodPost,
		Color: u_color.ColorYellow,
	},
	{
		Type:  MethodPut,
		Color: u_color.ColorYellow,
	},
}

func (m Method) ColorCli() string {
	return u_color.CliColor(m.getInfo().Color, m.String())
}

func (m Method) String() string {
	return string(m)
}

func (m Method) getInfo() methodInfo {
	if info, ok := methodInfoMap[m]; ok {
		return info
	}
	return methodInfo{
		Type:  m,
		Color: u_color.ColorGrey,
	}
}

func (m Method) GetListValidString() []string {
	var list []string
	for _, info := range methodInfoList {
		list = append(list, info.Type.String())
	}
	return list
}
