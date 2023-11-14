package u_psql

import (
	"fmt"
	"strings"
)

type Args struct {
	ArgList   []any
	ValueList []string
}

func ArgsNew() *Args {
	return &Args{
		ArgList:   make([]any, 0),
		ValueList: make([]string, 0),
	}
}

func (v *Args) Arg(arg any) {
	v.ArgList = append(v.ArgList, arg)
}

func (v *Args) Column(column string, arg any) {
	v.ValueList = append(v.ValueList, fmt.Sprintf("%s = $%d", column, len(v.ArgList)+1))
	v.Arg(arg)
}

func (v *Args) ColumnStatement(column string, arg any) {
	v.ValueList = append(v.ValueList, fmt.Sprintf("%s$%d", column, len(v.ArgList)+1))
	v.Arg(arg)
}

func (v *Args) StatementUpdateSet() string {
	return strings.Join(v.ValueList, ",\n\t")
}

func (v *Args) StatementWhereAnd() string {
	return strings.Join(v.ValueList, " AND ")
}
