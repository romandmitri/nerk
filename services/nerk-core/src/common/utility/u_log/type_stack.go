package u_log

import (
	"encoding/json"
	"fmt"
	"runtime/debug"

	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_json"
)

type Stack string

func StackFromDebug() Stack {
	return Stack(debug.Stack())
}

// LogJson implements DetailsJson interface.
func (s Stack) LogJson() json.RawMessage {
	return u_json.Encode(s)
}

// LogTerm implements DetailsTerm interface.
func (s Stack) LogTerm(color u_color.Color) string {
	c := u_color.CliColorFunc(color)
	return c(fmt.Sprintf("%s", s))
}
