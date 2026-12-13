package collector

// HealthStatus represents the health condition of a resource.
type HealthStatus string

const (
	HealthHealthy  HealthStatus = "HEALTHY"
	HealthWarning  HealthStatus = "WARNING"
	HealthCritical HealthStatus = "CRITICAL"
	HealthNA       HealthStatus = "N/A"
)

// Health thresholds.
const (
	CPUWarning     = 70.0
	CPUCritical    = 85.0
	MemoryWarning  = 75.0
	MemoryCritical = 90.0
)

// EvaluateThreshold evaluates utilization against warning
// and critical thresholds.
func EvaluateThreshold(
	value float64,
	warning float64,
	critical float64,
) HealthStatus {

	if value >= critical {
		return HealthCritical
	}

	if value >= warning {
		return HealthWarning
	}

	return HealthHealthy
}

// EvaluatePodHealth evaluates pod health using its resource limit
// when available, otherwise its resource request.
func EvaluatePodHealth(
	usage int64,
	request int64,
	limit int64,
	warning float64,
	critical float64,
) (HealthStatus, string, float64, bool) {

	var capacity int64
	var basis string

	if limit > 0 {
		capacity = limit
		basis = "Limit"
	} else if request > 0 {
		capacity = request
		basis = "Request"
	} else {
		return HealthNA, "No request or limit", 0, false
	}

	percentage, valid := CalculateUtilization(usage, capacity)

	if !valid {
		return HealthNA, basis, 0, false
	}

	return EvaluateThreshold(percentage, warning, critical),
		basis, percentage, true
}
