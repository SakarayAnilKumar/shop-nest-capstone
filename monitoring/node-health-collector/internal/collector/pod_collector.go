package collector

import (
	"context"

	kubeclient "github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/kubernetes"

	corev1 "k8s.io/api/core/v1"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
)

// PodReport contains processed resource information about a pod.
type PodReport struct {
	Namespace string
	Name      string

	CPUUsageMilli    int64
	MemoryUsageBytes int64

	CPURequestMilli    int64
	CPULimitMilli      int64
	MemoryRequestBytes int64
	MemoryLimitBytes   int64

	CPURequestUtilization    float64
	CPULimitUtilization      float64
	MemoryRequestUtilization float64
	MemoryLimitUtilization   float64

	CPUHealth    HealthStatus
	MemoryHealth HealthStatus

	CPUHealthBasis    string
	MemoryHealthBasis string
	Ready             bool
	Phase             string
	MetricsAvailable  bool

	// Sprint 3: Pod health and recovery information
	Unhealthy         bool
	UnhealthyReasons  []string
	RestartCount      int32
	OwnerKind         string
	OwnerName         string
	RecoveryCandidate bool

	UID string
}

// PodCollector collects and processes Kubernetes pod information.
type PodCollector struct {
	client *kubeclient.Clients
}

// NewPodCollector creates a new pod collector.
func NewPodCollector(client *kubeclient.Clients) *PodCollector {
	return &PodCollector{
		client: client,
	}
}

func (c *PodCollector) Collect(
	ctx context.Context,
) ([]PodReport, error) {

	pods, err := c.client.ListPods(ctx)
	if err != nil {
		return nil, err
	}

	podMetrics, err := c.client.ListPodMetrics(ctx)
	if err != nil {
		return nil, err
	}

	// Index metrics by namespace/name.
	metricsMap := make(map[string]metricsv1beta1.PodMetrics, len(podMetrics))

	for _, metric := range podMetrics {
		key := metric.Namespace + "/" + metric.Name
		metricsMap[key] = metric
	}

	reports := make([]PodReport, 0, len(pods))

	// Process every pod, even when metrics are unavailable.
	for _, pod := range pods {
		key := pod.Namespace + "/" + pod.Name

		metric, exists := metricsMap[key]

		report := processPod(pod, metric)
		report.MetricsAvailable = exists
		if !exists {
			report.CPUHealth = HealthNA
			report.MemoryHealth = HealthNA
			report.CPUHealthBasis = "N/A"
			report.MemoryHealthBasis = "N/A"
		}
		reports = append(reports, report)
	}

	return reports, nil
}

// Collect retrieves and processes pod information.
// func (c *PodCollector) Collect(
// 	ctx context.Context,
// ) ([]PodReport, error) {

// 	pods, err := c.client.ListPods(ctx)
// 	if err != nil {
// 		return nil, err
// 	}

// 	podMetrics, err := c.client.ListPodMetrics(ctx)
// 	if err != nil {
// 		return nil, err
// 	}

// 	// Index pod specifications by namespace/name.
// 	podMap := make(map[string]corev1.Pod, len(pods))

// 	for _, pod := range pods {
// 		key := pod.Namespace + "/" + pod.Name
// 		podMap[key] = pod
// 	}

// 	reports := make([]PodReport, 0, len(podMetrics))

// 	for _, metric := range podMetrics {

// 		key := metric.Namespace + "/" + metric.Name

// 		podSpec, exists := podMap[key]
// 		if !exists {
// 			// Skip metrics if the corresponding pod specification
// 			// is no longer available.
// 			continue
// 		}

// 		report := processPod(podSpec, metric)
// 		reports = append(reports, report)
// 	}

// 	return reports, nil
// }

// processPod calculates resource usage and utilization for a pod.
func processPod(
	pod corev1.Pod,
	metric metricsv1beta1.PodMetrics,
) PodReport {

	report := PodReport{
		Namespace: pod.Namespace,
		Name:      pod.Name,

		CPUHealth:    HealthNA,
		MemoryHealth: HealthNA,
		UID:          string(pod.UID),
	}
	report.Phase = string(pod.Status.Phase)
	if report.Phase == "" {
		report.Phase = "Unknown"
	}

	report.Ready = false
	for _, condition := range pod.Status.Conditions {
		if condition.Type == corev1.PodReady {
			report.Ready = condition.Status == corev1.ConditionTrue
			break
		}
	}

	report.Unhealthy,
		report.UnhealthyReasons,
		report.RestartCount,
		report.OwnerKind,
		report.OwnerName,
		report.RecoveryCandidate = inspectPodHealth(pod)
	// Aggregate requests and limits across regular containers.
	for _, container := range pod.Spec.Containers {

		requests := container.Resources.Requests
		limits := container.Resources.Limits

		if value, ok := requests[corev1.ResourceCPU]; ok {
			report.CPURequestMilli += value.MilliValue()
		}

		if value, ok := limits[corev1.ResourceCPU]; ok {
			report.CPULimitMilli += value.MilliValue()
		}

		if value, ok := requests[corev1.ResourceMemory]; ok {
			report.MemoryRequestBytes += value.Value()
		}

		if value, ok := limits[corev1.ResourceMemory]; ok {
			report.MemoryLimitBytes += value.Value()
		}
	}

	// Aggregate live usage across containers.
	for _, container := range metric.Containers {

		report.CPUUsageMilli += container.Usage.Cpu().MilliValue()

		report.MemoryUsageBytes += container.Usage.Memory().Value()
	}

	// CPU request utilization.
	report.CPURequestUtilization, _ = CalculateUtilization(
		report.CPUUsageMilli,
		report.CPURequestMilli,
	)

	// CPU limit utilization.
	report.CPULimitUtilization, _ = CalculateUtilization(
		report.CPUUsageMilli,
		report.CPULimitMilli,
	)

	// Memory request utilization.
	report.MemoryRequestUtilization, _ = CalculateUtilization(
		report.MemoryUsageBytes,
		report.MemoryRequestBytes,
	)

	// Memory limit utilization.
	report.MemoryLimitUtilization, _ = CalculateUtilization(
		report.MemoryUsageBytes,
		report.MemoryLimitBytes,
	)

	// Evaluate CPU health using limit first, then request.
	report.CPUHealth,
		report.CPUHealthBasis,
		_, _ = EvaluatePodHealth(
		report.CPUUsageMilli,
		report.CPURequestMilli,
		report.CPULimitMilli,
		CPUWarning,
		CPUCritical,
	)

	// Evaluate memory health using limit first, then request.
	report.MemoryHealth,
		report.MemoryHealthBasis,
		_, _ = EvaluatePodHealth(
		report.MemoryUsageBytes,
		report.MemoryRequestBytes,
		report.MemoryLimitBytes,
		MemoryWarning,
		MemoryCritical,
	)

	return report
}
