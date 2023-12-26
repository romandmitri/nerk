package u_storage

type Filename string // ie: "abc.png"

func (f Filename) String() string {
	return string(f)
}
