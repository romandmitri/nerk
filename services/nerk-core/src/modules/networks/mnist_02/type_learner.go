package mnist_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
)

type Learner struct {
	Rate  Value
	Decay Value
}

func LearnerImport(in ExportLearner) *Learner {
	return &Learner{
		Rate:  in.Rate,
		Decay: in.Decay,
	}
}

func (l *Learner) CliPrint() {
	u_cli.PrintLn(fmt.Sprintf("↳ Learner... rate[%s] decay[%s]",
		l.Rate.CliString(5),
		l.Decay.CliString(3),
	))
}

func (l *Learner) Export() ExportLearner {
	return ExportLearner{
		Rate:  l.Rate,
		Decay: l.Decay,
	}
}

func (l *Learner) Reduce() {
	l.Rate *= l.Decay
}
