package entry_api_type

import "nerk-core/src/common/utility/u_color"

type AuthorizationInfo struct {
	Type  Authorization
	Color u_color.Color
}

var authorizationInfoMap = make(map[Authorization]AuthorizationInfo)
var authorizationInfoList = []AuthorizationInfo{
	{
		Type:  AuthorizationPublic,
		Color: u_color.ColorGreen,
	},
	{
		Type:  AuthorizationHeaderJwt,
		Color: u_color.ColorYellow,
	},
	{
		Type:  AuthorizationQueryJwt,
		Color: u_color.ColorYellow,
	},
}
