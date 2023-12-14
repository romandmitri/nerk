package net_02_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
)

type Learner struct {
	Rate Value
}

func (l *Learner) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("↳ Learner... rate[%s]",
		l.Rate.CliString(),
	))
}
