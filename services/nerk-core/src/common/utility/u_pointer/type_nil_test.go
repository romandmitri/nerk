package u_pointer_test

import (
	"nerk-core/src/common/utility/u_pointer"
	"nerk-core/src/common/utility/u_test"
	"testing"
)

type Nil struct{}

func (n *Nil) IsNil() bool {
	return n == nil
}

func TestIsNothing(t *testing.T) {
	t.Parallel()

	var s0 *Nil
	s1 := Nil{}

	for i, test := range []struct {
		out bool
		in  []u_pointer.Nil
	}{
		{out: true, in: []u_pointer.Nil{}},
		{out: true, in: []u_pointer.Nil{s0}},
		{out: true, in: []u_pointer.Nil{s0, s0}},
		{out: false, in: []u_pointer.Nil{&s1}},
		{out: false, in: []u_pointer.Nil{&s1, s0}},
	} {
		out := u_pointer.IsAllNil(test.in...)
		u_test.Assert(t, out == test.out, i, test.out, out)
	}
}

func TestIsSomething(t *testing.T) {
	t.Parallel()

	var s0 *Nil
	s1 := Nil{}

	for i, test := range []struct {
		out bool
		in  []u_pointer.Nil
	}{
		{out: true, in: []u_pointer.Nil{}},
		{out: false, in: []u_pointer.Nil{s0}},
		{out: false, in: []u_pointer.Nil{s0, s0}},
		{out: true, in: []u_pointer.Nil{&s1}},
		{out: false, in: []u_pointer.Nil{&s1, s0}},
	} {
		out := u_pointer.IsAllNotNil(test.in...)
		u_test.Assert(t, out == test.out, i, test.out, out)
	}
}

func TestIsSame(t *testing.T) {

}
