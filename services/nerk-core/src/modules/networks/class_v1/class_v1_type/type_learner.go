package class_v1_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
)

type Learner struct {
	Rate     Value
	Decrease Value
}

func LearnerNew(rate Value, decrease Value) *Learner {
	return &Learner{
		Rate:     rate,
		Decrease: decrease,
	}
}

func (l *Learner) AfterEpoch() {
	l.Rate *= l.Decrease
}

func (l *Learner) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("↳ Learner... rate[%s]",
		l.Rate.CliStringAll(),
	))
}
