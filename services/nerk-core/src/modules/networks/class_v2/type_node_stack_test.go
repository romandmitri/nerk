package class_v2_test

import (
	"nerk-core/src/modules/networks/class_v2"
	"testing"
)

func BenchmarkNodeStack_ApplyValues(b *testing.B) {
	nodeStack := class_v2.NodeStackNew(3, 32, 32)
	valueStack := class_v2.ValueStackNew(3, 32, 32)
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		nodeStack.ApplyValues(valueStack, 0)
	}
}
