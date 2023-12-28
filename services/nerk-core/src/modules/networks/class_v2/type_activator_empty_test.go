package class_v2_test

import (
	"nerk-core/src/modules/networks/class_v2"
	"testing"
)

func BenchmarkActivatorEmpty_ActivateValue(b *testing.B) {
	activator := &class_v2.ActivatorEmpty{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		activator.ActivateValue(1)
		activator.ActivateValue(-1)
	}
}

func BenchmarkActivatorEmpty_DeactivateValue(b *testing.B) {
	activator := &class_v2.ActivatorEmpty{}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		activator.DeactivateValue(1)
		activator.DeactivateValue(-1)
	}
}
