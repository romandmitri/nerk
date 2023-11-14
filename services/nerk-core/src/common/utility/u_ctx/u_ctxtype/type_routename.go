package u_ctxtype

type RouteName string

func (rn RouteName) String() string {
	return string(rn)
}
