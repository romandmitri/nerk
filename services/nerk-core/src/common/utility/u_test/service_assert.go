package u_test

import "testing"

func Assert(t *testing.T, isPass bool, id any, expect any, result any) {
	if !isPass {
		t.Fatalf(FailInstruction{
			Id:     id,
			Expect: expect,
			Result: result,
		}.CliTo())
	}
}
