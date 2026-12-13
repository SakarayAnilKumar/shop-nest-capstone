package collector

import "testing"

func TestEvaluateThreshold(t *testing.T) {

	tests := []struct {
		name     string
		value    float64
		expected HealthStatus
	}{
		{"Healthy", 50, HealthHealthy},
		{"CPU warning boundary", 70, HealthWarning},
		{"CPU critical boundary", 85, HealthCritical},
		{"Memory warning", 75, HealthWarning},
		{"Memory critical", 90, HealthCritical},
		{"Below threshold", 69, HealthHealthy},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			actual := EvaluateThreshold(
				tt.value,
				CPUWarning,
				CPUCritical,
			)

			if actual != tt.expected {
				t.Errorf(
					"expected %s, got %s",
					tt.expected,
					actual,
				)
			}
		})
	}
}

func TestEvaluatePodHealth(t *testing.T) {

	tests := []struct {
		name          string
		usage         int64
		request       int64
		limit         int64
		expected      HealthStatus
		expectedBasis string
	}{
		{
			"Use limit",
			900,
			1000,
			1000,
			HealthCritical,
			"Limit",
		},
		{
			"Fallback to request",
			800,
			1000,
			0,
			HealthWarning,
			"Request",
		},
		{
			"No request or limit",
			500,
			0,
			0,
			HealthNA,
			"No request or limit",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			status, basis, _, _ := EvaluatePodHealth(
				tt.usage,
				tt.request,
				tt.limit,
				CPUWarning,
				CPUCritical,
			)

			if status != tt.expected {
				t.Errorf(
					"expected health %s, got %s",
					tt.expected,
					status,
				)
			}

			if basis != tt.expectedBasis {
				t.Errorf(
					"expected basis %s, got %s",
					tt.expectedBasis,
					basis,
				)
			}
		})
	}
}
