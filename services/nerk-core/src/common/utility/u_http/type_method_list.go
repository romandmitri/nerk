package u_http

type MethodList []Method

func (ml MethodList) IsHas(in Method) bool {
	for _, m := range ml {
		if m == in {
			return true
		}
	}
	return false
}
