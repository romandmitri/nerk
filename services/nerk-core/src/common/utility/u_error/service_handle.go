package u_error

import (
	"errors"
	"fmt"
	"nerk-core/src/common/utility/u_color"
)

func Handle(err error) {
	if err == nil {
		return
	}
	panic(u_color.CliRedLight(fmt.Sprint(err)))
}

func Throw(in string) {
	Handle(errors.New(in))
}
