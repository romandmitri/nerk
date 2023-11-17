package network_type

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
)

type Learner struct {
	Rate Value

	// RateEpoch to adjust Rate after each epoch.
	RateEpoch Value
}

func LearnerNew() *Learner {
	return &Learner{
		Rate:      0.01,
		RateEpoch: .98,
	}
}

func (l *Learner) AfterEpoch() {
	l.Rate *= l.RateEpoch
}

func (l *Learner) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("↳ Learner... rate[%s]",
		l.Rate.CliStringAll(),
	))
}
