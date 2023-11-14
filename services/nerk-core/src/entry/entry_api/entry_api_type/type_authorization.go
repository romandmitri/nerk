package entry_api_type

import "nerk-core/src/common/utility/u_color"

type Authorization string

const (
	AuthorizationPublic    Authorization = "public"
	AuthorizationHeaderJwt Authorization = "header-jwt"
	AuthorizationQueryJwt  Authorization = "query-jwt"
)

func (a Authorization) ColorCli() string {
	return u_color.CliColor(a.GetInfo().Color, a.String())
}

func (a Authorization) GetInfo() AuthorizationInfo {
	if info, ok := authorizationInfoMap[a]; ok {
		return info
	}
	return AuthorizationInfo{
		Type:  a,
		Color: u_color.ColorGrey,
	}
}

func (a Authorization) String() string {
	return string(a)
}
