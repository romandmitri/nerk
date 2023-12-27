package mnist_02

import (
	"fmt"
	"nerk-core/src/common/utility/u_cli"
	"nerk-core/src/common/utility/u_color"
	"nerk-core/src/common/utility/u_progress"
)

type FilterList []*Filter

func (fl *FilterList) Append(in *Filter) {
	*fl = append(*fl, in)
}

func (fl FilterList) Export() ExportFilterList {
	list := ExportFilterList{}
	for _, f := range fl {
		list.Append(f.Export())
	}
	return list
}

func (fl FilterList) Length() int {
	return len(fl)
}

func (fl FilterList) Print() {
	u_cli.PrintLn(fmt.Sprintf("↳ FilterList... length[%s]",
		u_color.CliYellow(fmt.Sprintf("%d", fl.Length())),
	))
	p := u_progress.ProgressNew(fl.Length())
	for _, f := range fl {
		p.Increment()
		f.Print(p)
	}
}

func (fl FilterList) Shape() Shape {
	return Shape(fmt.Sprintf("%dx %s",
		fl.Length(),
		fl[0].Shape(),
	))
}
