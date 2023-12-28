package class_v2_test

import (
	"nerk-core/src/modules/networks/class_v2"
	"testing"
)

func BenchmarkActivatorSoftmax_ActivateValue(b *testing.B) {
	activator := &class_v2.ActivatorSoftmax{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		activator.ActivateValue(1)
		activator.ActivateValue(-1)
	}
}

func BenchmarkActivatorSoftmax_DeactivateValue(b *testing.B) {
	activator := &class_v2.ActivatorSoftmax{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		activator.DeactivateValue(1)
		activator.DeactivateValue(-1)
	}
}
