package mnist_01_type

import "nerk-core/src/common/utility/u_color"

type Label string

func (l Label) CliString() string {
	return u_color.CliGreen(l.String())
}

func (l Label) Pointer() *Label {
	return &l
}

func (l Label) String() string {
	return string(l)
}
