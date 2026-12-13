package collector

import (
	"math"
	"testing"
)

func TestCalculateUtilization(t *testing.T) {

	tests := []struct {
		name       string
		usage      int64
		capacity   int64
		expected   float64
		shouldPass bool
	}{
		{"Normal usage", 500, 2000, 25.0, true},
		{"Zero usage", 0, 2000, 0.0, true},
		{"Full utilization", 2000, 2000, 100.0, true},
		{"Zero capacity", 500, 0, 0.0, false},
		{"Negative capacity", 500, -100, 0.0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			actual, valid := CalculateUtilization(
				tt.usage,
				tt.capacity,
			)

			if valid != tt.shouldPass {
				t.Fatalf(
					"expected valid=%v, got %v",
					tt.shouldPass,
					valid,
				)
			}

			if tt.shouldPass &&
				math.Abs(actual-tt.expected) > 0.001 {
				t.Errorf(
					"expected %.2f, got %.2f",
					tt.expected,
					actual,
				)
			}
		})
	}
}
