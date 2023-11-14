package u_http

type IP string

func (ip IP) Pointer() *IP {
	return &ip
}

func (ip IP) String() string {
	return string(ip)
}
