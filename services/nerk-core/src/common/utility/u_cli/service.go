// Deprecated: TODO: reidenzon - Rename to [m_print] package instead.
package u_cli

import (
	"os"

	"nerk-core/src/common/utility/u_error"
)

var targetOut = os.Stdout

// NullTargets is useful during tests to keep the console clean.
func NullTargets() {
	var err error
	targetOut, err = os.OpenFile(os.DevNull, os.O_WRONLY, 0666)
	u_error.Handle(err)
}
