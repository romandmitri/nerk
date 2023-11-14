package u_string

import (
	"fmt"
	"strings"
)

// IsEmpty will check non-nil and trim whitespace to make a determination.
func IsEmpty(in *string) bool {
	if in == nil {
		return true
	}
	if len(strings.TrimSpace(*in)) == 0 {
		return true
	}
	return false
}

// IsEmptyStringer checks if given fmt.Stringer is empty.
func IsEmptyStringer(in fmt.Stringer) bool {
	if in == nil {
		return true
	}
	s := in.String()
	return IsEmpty(&s)
}
