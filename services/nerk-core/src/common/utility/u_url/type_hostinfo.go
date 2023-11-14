package u_url

import "nerk-core/src/common/config"

type HostInfo struct {
	Host     Host
	Relative Url
}

func (hi HostInfo) GetBase() Url {
	return Url(config.V.UrlBase) + hi.Relative
}

var hostInfoMap = map[Host]HostInfo{}
var hostInfoList = []HostInfo{
	{
		Host:     HostCore,
		Relative: "/api",
	},
	{
		Host:     HostMail,
		Relative: "/mail",
	},
	{
		Host:     HostWeb,
		Relative: "", // this is root!
	},
}
