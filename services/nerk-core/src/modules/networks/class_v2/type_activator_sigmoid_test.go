package class_v2_test

import (
	"nerk-core/src/modules/networks/class_v2"
	"testing"
)

func BenchmarkActivatorSigmoid_ActivateValue(b *testing.B) {
	activator := &class_v2.ActivatorSigmoid{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		activator.ActivateValue(1)
		activator.ActivateValue(-1)
	}
}

func BenchmarkActivatorSigmoid_DeactivateValue(b *testing.B) {
	activator := &class_v2.ActivatorSigmoid{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		activator.DeactivateValue(1)
		activator.DeactivateValue(-1)
	}
}
