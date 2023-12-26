package u_storage

import (
	"fmt"
	"nerk-core/src/common/config"
	"nerk-core/src/common/utility/u_color"
)

type Key string // ie: "2023/12/26/abc.png"

func (k Key) Absolute() Absolute {
	return Absolute(fmt.Sprintf("%s/data/%s", config.V.AppRoot, k))
}

func (k Key) Cli() string {
	return u_color.CliCyan(k.String())
}

func (k Key) Host() Host {
	return Host(fmt.Sprintf("%s/data/%s", config.V.PathRootCore, k))
}

func (k Key) String() string {
	return string(k)
}
