package u_guid

type GUID string

func (g GUID) Pointer() *GUID {
	return &g
}

func (g GUID) String() string {
	return string(g)
}
