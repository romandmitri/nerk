package u_url

import "strings"

type Host string

const (
	HostCore Host = "core"
	HostMail Host = "mail"
	HostWeb  Host = "web"
)

func (h Host) GetInfo() HostInfo {
	if info, ok := hostInfoMap[h]; ok {
		info.Host = h
		return info
	}
	return HostInfo{
		Host:     h,
		Relative: "",
	}
}

func (h Host) GetUrl(path string) Url {
	path = strings.Trim(path, "/")
	return h.GetInfo().GetBase() + Url("/"+path)
}
func (h Host) String() string {
	return string(h)
}
