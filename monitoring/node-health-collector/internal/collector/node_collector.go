package collector

import (
	"context"

	kubeclient "github.com/SakarayAnilKumar/shop-nest-capstone/monitoring/node-health-collector/internal/kubernetes"

	corev1 "k8s.io/api/core/v1"
)

// NodeReport contains processed information about a Kubernetes node.
type NodeReport struct {
	Name   string
	Status string

	CPUCapacity    string
	MemoryCapacity string

	CPUUsage    string
	MemoryUsage string

	CPUUtilization    float64
	MemoryUtilization float64

	CPUHealth    HealthStatus
	MemoryHealth HealthStatus

	MetricsAvailable bool

	CPUUsageMilli    int64
	MemoryUsageBytes int64
}

// NodeCollector collects and processes Kubernetes node information.
type NodeCollector struct {
	client *kubeclient.Clients
}

// NewNodeCollector creates a new node collector.
func NewNodeCollector(client *kubeclient.Clients) *NodeCollector {
	return &NodeCollector{
		client: client,
	}
}

// Collect retrieves and processes node information.
func (c *NodeCollector) Collect(
	ctx context.Context,
) ([]NodeReport, error) {

	nodes, err := c.client.ListNodes(ctx)
	if err != nil {
		return nil, err
	}

	metricsMap, err := c.client.ListNodeMetrics(ctx)
	if err != nil {
		return nil, err
	}

	reports := make([]NodeReport, 0, len(nodes))

	for _, node := range nodes {
		report := processNode(node, metricsMap)

		reports = append(reports, report)
	}

	return reports, nil
}

// processNode converts Kubernetes node data into a NodeReport.
func processNode(
	node corev1.Node,
	metricsMap map[string]corev1.ResourceList,
) NodeReport {

	report := NodeReport{
		Name:           node.Name,
		Status:         getNodeStatus(node),
		CPUCapacity:    node.Status.Capacity.Cpu().String(),
		MemoryCapacity: node.Status.Capacity.Memory().String(),
		CPUHealth:      HealthNA,
		MemoryHealth:   HealthNA,
	}

	usage, exists := metricsMap[node.Name]

	if !exists {
		return report
	}

	report.MetricsAvailable = true

	cpuCapacity := node.Status.Capacity.Cpu().MilliValue()
	memoryCapacity := node.Status.Capacity.Memory().Value()

	cpuUsage := usage.Cpu()
	memoryUsage := usage.Memory()

	report.CPUUsage = cpuUsage.String()
	report.MemoryUsage = memoryUsage.String()
	report.CPUUsageMilli = cpuUsage.MilliValue()
	report.MemoryUsageBytes = memoryUsage.Value()

	cpuPercentage, cpuValid := CalculateUtilization(
		cpuUsage.MilliValue(),
		cpuCapacity,
	)

	memoryPercentage, memoryValid := CalculateUtilization(
		memoryUsage.Value(),
		memoryCapacity,
	)

	if cpuValid {
		report.CPUUtilization = cpuPercentage
		report.CPUHealth = EvaluateThreshold(
			cpuPercentage,
			CPUWarning,
			CPUCritical,
		)
	}

	if memoryValid {
		report.MemoryUtilization = memoryPercentage
		report.MemoryHealth = EvaluateThreshold(
			memoryPercentage,
			MemoryWarning,
			MemoryCritical,
		)
	}

	return report
}

// getNodeStatus determines whether a node is Ready or NotReady.
func getNodeStatus(node corev1.Node) string {

	for _, condition := range node.Status.Conditions {
		if condition.Type == corev1.NodeReady {
			if condition.Status == corev1.ConditionTrue {
				return "Ready"
			}

			return "NotReady"
		}
	}

	return "NotReady"
}
