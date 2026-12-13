package exporter

import (
	"github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/collector"

	"github.com/prometheus/client_golang/prometheus"
)

// Exporter converts Kubernetes collector reports into Prometheus metrics.
type Exporter struct {
	registry *prometheus.Registry

	nodeCPUUsage       *prometheus.GaugeVec
	nodeMemoryUsage    *prometheus.GaugeVec
	nodeCPUUtilization *prometheus.GaugeVec
	nodeMemUtilization *prometheus.GaugeVec
	nodeReady          *prometheus.GaugeVec
	nodeMetricsAvail   *prometheus.GaugeVec
	nodeHealth         *prometheus.GaugeVec

	podCPUUsage       *prometheus.GaugeVec
	podMemoryUsage    *prometheus.GaugeVec
	podCPURequests    *prometheus.GaugeVec
	podCPULimits      *prometheus.GaugeVec
	podMemoryRequests *prometheus.GaugeVec
	podMemoryLimits   *prometheus.GaugeVec

	podCPURequestUtil *prometheus.GaugeVec
	podCPULimitUtil   *prometheus.GaugeVec
	podMemRequestUtil *prometheus.GaugeVec
	podMemLimitUtil   *prometheus.GaugeVec
	podHealth         *prometheus.GaugeVec
	podReady          *prometheus.GaugeVec
	podPhase          *prometheus.GaugeVec
}

// New creates and registers all Prometheus metrics.
func New() *Exporter {
	e := &Exporter{
		registry: prometheus.NewRegistry(),

		nodeCPUUsage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_node_cpu_usage_millicores",
			Help: "Current CPU usage of a Kubernetes node in millicores.",
		}, []string{"node"}),

		nodeMemoryUsage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_node_memory_usage_bytes",
			Help: "Current memory usage of a Kubernetes node in bytes.",
		}, []string{"node"}),

		nodeCPUUtilization: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_node_cpu_utilization_percent",
			Help: "CPU utilization percentage of a Kubernetes node.",
		}, []string{"node"}),

		nodeMemUtilization: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_node_memory_utilization_percent",
			Help: "Memory utilization percentage of a Kubernetes node.",
		}, []string{"node"}),

		nodeReady: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_node_ready",
			Help: "Whether a Kubernetes node is Ready (1) or NotReady (0).",
		}, []string{"node"}),

		nodeMetricsAvail: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_node_metrics_available",
			Help: "Whether resource metrics are available for a node.",
		}, []string{"node"}),

		nodeHealth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_node_health_status",
			Help: "Node health status, represented as a one-hot status metric.",
		}, []string{"node", "resource", "status"}),

		podCPUUsage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_cpu_usage_millicores",
			Help: "Current CPU usage of a Kubernetes pod in millicores.",
		}, []string{"namespace", "pod"}),

		podMemoryUsage: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_memory_usage_bytes",
			Help: "Current memory usage of a Kubernetes pod in bytes.",
		}, []string{"namespace", "pod"}),

		podCPURequests: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_cpu_request_millicores",
			Help: "Configured CPU request of a Kubernetes pod in millicores.",
		}, []string{"namespace", "pod"}),

		podCPULimits: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_cpu_limit_millicores",
			Help: "Configured CPU limit of a Kubernetes pod in millicores.",
		}, []string{"namespace", "pod"}),

		podMemoryRequests: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_memory_request_bytes",
			Help: "Configured memory request of a Kubernetes pod in bytes.",
		}, []string{"namespace", "pod"}),

		podMemoryLimits: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_memory_limit_bytes",
			Help: "Configured memory limit of a Kubernetes pod in bytes.",
		}, []string{"namespace", "pod"}),

		podCPURequestUtil: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_cpu_request_utilization_percent",
			Help: "Pod CPU usage as a percentage of its CPU request.",
		}, []string{"namespace", "pod"}),

		podCPULimitUtil: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_cpu_limit_utilization_percent",
			Help: "Pod CPU usage as a percentage of its CPU limit.",
		}, []string{"namespace", "pod"}),

		podMemRequestUtil: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_memory_request_utilization_percent",
			Help: "Pod memory usage as a percentage of its memory request.",
		}, []string{"namespace", "pod"}),

		podMemLimitUtil: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_memory_limit_utilization_percent",
			Help: "Pod memory usage as a percentage of its memory limit.",
		}, []string{"namespace", "pod"}),

		podHealth: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_health_status",
			Help: "Pod health status, represented as a one-hot status metric.",
		}, []string{"namespace", "pod", "resource", "status"}),
		podReady: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_ready",
			Help: "Whether a Kubernetes pod is Ready (1) or NotReady (0).",
		}, []string{"namespace", "pod"}),

		podPhase: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "shopnest_pod_phase",
			Help: "Current Kubernetes pod phase, represented as a one-hot metric.",
		}, []string{"namespace", "pod", "phase"}),
	}

	e.registry.MustRegister(
		e.nodeCPUUsage,
		e.nodeMemoryUsage,
		e.nodeCPUUtilization,
		e.nodeMemUtilization,
		e.nodeReady,
		e.nodeMetricsAvail,
		e.nodeHealth,
		e.podCPUUsage,
		e.podMemoryUsage,
		e.podCPURequests,
		e.podCPULimits,
		e.podMemoryRequests,
		e.podMemoryLimits,
		e.podCPURequestUtil,
		e.podCPULimitUtil,
		e.podMemRequestUtil,
		e.podMemLimitUtil,
		e.podHealth,
		e.podReady,
		e.podPhase,
	)

	return e
}

// Registry returns the Prometheus registry used by this exporter.
func (e *Exporter) Registry() *prometheus.Registry {
	return e.registry
}

// Update refreshes Prometheus metrics using the latest collector reports.
func (e *Exporter) Update(
	nodeReports []collector.NodeReport,
	podReports []collector.PodReport,
) {
	// Remove old label combinations so deleted pods/nodes do not remain
	// visible with stale values after the next collection.
	e.resetMetrics()

	for _, report := range nodeReports {
		e.nodeReady.WithLabelValues(report.Name).Set(boolToFloat(report.Status == "Ready"))
		e.nodeMetricsAvail.WithLabelValues(report.Name).Set(boolToFloat(report.MetricsAvailable))

		e.setHealth(
			e.nodeHealth,
			[]string{report.Name, "cpu"},
			report.CPUHealth,
		)
		e.setHealth(
			e.nodeHealth,
			[]string{report.Name, "memory"},
			report.MemoryHealth,
		)

		if !report.MetricsAvailable {
			continue
		}

		e.nodeCPUUsage.WithLabelValues(report.Name).Set(float64(report.CPUUsageMilli))
		e.nodeMemoryUsage.WithLabelValues(report.Name).Set(float64(report.MemoryUsageBytes))
		e.nodeCPUUtilization.WithLabelValues(report.Name).Set(report.CPUUtilization)
		e.nodeMemUtilization.WithLabelValues(report.Name).Set(report.MemoryUtilization)
	}

	for _, report := range podReports {
		labels := []string{report.Namespace, report.Name}
		e.podReady.WithLabelValues(labels...).Set(boolToFloat(report.Ready))

		// Export the current pod phase as a one-hot metric.
		phases := []string{"Pending", "Running", "Succeeded", "Failed", "Unknown"}

		for _, phase := range phases {
			value := 0.0
			if report.Phase == phase {
				value = 1
			}

			e.podPhase.WithLabelValues(
				report.Namespace,
				report.Name,
				phase,
			).Set(value)
		}

		if report.MetricsAvailable {
			e.podCPUUsage.WithLabelValues(labels...).Set(float64(report.CPUUsageMilli))
			e.podMemoryUsage.WithLabelValues(labels...).Set(float64(report.MemoryUsageBytes))

			e.podCPURequests.WithLabelValues(labels...).Set(float64(report.CPURequestMilli))
			e.podCPULimits.WithLabelValues(labels...).Set(float64(report.CPULimitMilli))
			e.podMemoryRequests.WithLabelValues(labels...).Set(float64(report.MemoryRequestBytes))
			e.podMemoryLimits.WithLabelValues(labels...).Set(float64(report.MemoryLimitBytes))

			if report.CPURequestMilli > 0 {
				e.podCPURequestUtil.WithLabelValues(labels...).Set(report.CPURequestUtilization)
			}
			if report.CPULimitMilli > 0 {
				e.podCPULimitUtil.WithLabelValues(labels...).Set(report.CPULimitUtilization)
			}
			if report.MemoryRequestBytes > 0 {
				e.podMemRequestUtil.WithLabelValues(labels...).Set(report.MemoryRequestUtilization)
			}
			if report.MemoryLimitBytes > 0 {
				e.podMemLimitUtil.WithLabelValues(labels...).Set(report.MemoryLimitUtilization)
			}
			e.setHealth(
				e.podHealth,
				[]string{report.Namespace, report.Name, "cpu"},
				report.CPUHealth,
			)
			e.setHealth(
				e.podHealth,
				[]string{report.Namespace, report.Name, "memory"},
				report.MemoryHealth,
			)
		}

	}
}

// resetMetrics clears all previous samples before a fresh collection.
func (e *Exporter) resetMetrics() {
	e.nodeCPUUsage.Reset()
	e.nodeMemoryUsage.Reset()
	e.nodeCPUUtilization.Reset()
	e.nodeMemUtilization.Reset()
	e.nodeReady.Reset()
	e.nodeMetricsAvail.Reset()
	e.nodeHealth.Reset()

	e.podCPUUsage.Reset()
	e.podMemoryUsage.Reset()
	e.podCPURequests.Reset()
	e.podCPULimits.Reset()
	e.podMemoryRequests.Reset()
	e.podMemoryLimits.Reset()
	e.podCPURequestUtil.Reset()
	e.podCPULimitUtil.Reset()
	e.podMemRequestUtil.Reset()
	e.podMemLimitUtil.Reset()
	e.podHealth.Reset()
	e.podReady.Reset()
	e.podPhase.Reset()
}

// setHealth exports a one-hot metric for the supplied health status.
func (e *Exporter) setHealth(
	metric *prometheus.GaugeVec,
	labels []string,
	health collector.HealthStatus,
) {
	metric.WithLabelValues(append(labels, string(health))...).Set(1)
}

func boolToFloat(value bool) float64 {
	if value {
		return 1
	}
	return 0
}
