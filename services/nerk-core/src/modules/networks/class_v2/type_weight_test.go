package class_v2_test

import (
	"nerk-core/src/modules/networks/class_v2"
	"testing"
)

func BenchmarkWeight_Add(b *testing.B) {
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := class_v2.Weight{Value: 0}
		w.Add(.1)
	}
}
