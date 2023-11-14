package u_log

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_error"
	"os"
	"strings"
)

// LoggerTerm implements u_log.LoggerInterface interface.
type LoggerTerm struct{}

func (l LoggerTerm) Log(in LogInstruction) {
	Queue(QueueInstruction{
		In: in,
		Write: func() {

			color := in.Level.GetInfo().Color
			c := func(input string) string {
				return u_color.CliColor(color, input)
			}

			pl := in.Ctx.LogPointList()

			out := fmt.Sprintf("%sLOG [%s] %s [%s][%s] d[%s]",
				u_color.CliReset,
				//c(m_cli.PrintPadString(10, strings.ToUpper(in.Level.String()))),
				c(strings.ToUpper(in.Level.String())),
				func() string {
					outList := make([]string, 0)
					for _, p := range pl {
						outList = append(outList, fmt.Sprintf("%s[%s]", p.Key, c(p.Value)))
					}
					return strings.Join(outList, " ")
				}(),
				c(in.Location.String()),
				c(in.Logic.String()),
				in.Details.LogTerm(color),
			)

			_, err := os.Stdout.WriteString(out + "\n")
			u_error.Handle(err)
		},
	})
}
