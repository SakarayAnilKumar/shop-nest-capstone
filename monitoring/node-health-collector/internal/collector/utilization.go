package collector

// CalculateUtilization calculates resource utilization percentage.
//
// usage and capacity must use the same unit.
// Returns false when capacity is zero or negative.
func CalculateUtilization(
	usage int64,
	capacity int64,
) (float64, bool) {

	if capacity <= 0 {
		return 0, false
	}

	percentage := float64(usage) / float64(capacity) * 100

	return percentage, true
}
