package u_storage

import "nerk-core/src/common/utility/u_color"

type Host string // ie: "/src/romandmitri/nerk/service/nerk-core/data/2023/12/26/abc.png"

func (h Host) Cli() string {
	return u_color.CliGreen("file://" + h.String())
}

func (h Host) String() string {
	return string(h)
}
