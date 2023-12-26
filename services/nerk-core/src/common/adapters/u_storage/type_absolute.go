package u_storage

type Absolute string // ie: "/src/data/2023/05/08/abc.png"

func (a Absolute) String() string {
	return string(a)
}
