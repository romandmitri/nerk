package u_string

import (
	"fmt"
	"strings"
)

type String string

func (s String) IsPrefixOf(in string) bool {
	return strings.HasPrefix(in, s.String())
}

func (s String) IsPrefixOfAny(inList ...fmt.Stringer) bool {
	for _, in := range inList {
		if s.IsPrefixOf(in.String()) {
			return true
		}
	}
	return false
}

func (s String) Pointer() *String {
	return &s
}

func (s String) String() string {
	return string(s)
}

func Stringer(v string) fmt.Stringer {
	return String(v)
}
