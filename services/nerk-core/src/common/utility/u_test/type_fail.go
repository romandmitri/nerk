package u_test

import (
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

type FailInstruction struct {
	Id     interface{}
	Expect interface{}
	Result interface{}
}

func (f FailInstruction) CliTo() string {
	return fmt.Sprintf("Test [%s] expects [%s] == [%s]",
		u_color.CliYellow(fmt.Sprintf("%v", f.Id)),
		u_color.CliGreen(fmt.Sprintf("%v", f.Expect)),
		u_color.CliRed(fmt.Sprintf("%v", f.Result)),
	)
}
