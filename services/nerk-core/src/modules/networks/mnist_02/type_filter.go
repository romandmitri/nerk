package mnist_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_progress"
)

type Filter struct {
	Bias    *Weight
	Weights WeightStack
}

func (f Filter) Depth() int {
	return f.Weights.Depth()
}

func (f Filter) Export() ExportFilter {
	return ExportFilter{
		Bias:    f.Bias.Guid,
		Weights: f.Weights.Export(),
	}
}

func (f Filter) Height() int {
	return f.Weights.Height()
}

func (f Filter) Shape() Shape {
	return f.Weights.Shape()
}

func (f Filter) Print(p *u_progress.Progress) {
	u_cli.PrintLn(fmt.Sprintf("  ↳ %s Filter... shape[%s] bias[%s]",
		p.CliTo(),
		f.Shape().Cli(),
		f.Bias.CliString(5),
	))
	f.Weights.Print()
}

func (f Filter) Width() int {
	return f.Weights.Width()
}
