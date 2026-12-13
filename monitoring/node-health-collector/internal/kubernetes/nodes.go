package kubernetes

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ListNodes retrieves all nodes from the Kubernetes cluster.
func (c *Clients) ListNodes(ctx context.Context) ([]corev1.Node, error) {

	nodes, err := c.Core.CoreV1().Nodes().List(
		ctx,
		metav1.ListOptions{},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve nodes: %w", err)
	}

	return nodes.Items, nil
}

// ListNodeMetrics retrieves live CPU and memory usage for all nodes.
func (c *Clients) ListNodeMetrics(
	ctx context.Context,
) (map[string]corev1.ResourceList, error) {

	nodeMetrics, err := c.Metrics.MetricsV1beta1().
		NodeMetricses().
		List(ctx, metav1.ListOptions{})

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve node metrics: %w", err)
	}

	// Map metrics using node name as the key.
	metricsMap := make(map[string]corev1.ResourceList, len(nodeMetrics.Items))

	for _, metric := range nodeMetrics.Items {
		metricsMap[metric.Name] = metric.Usage
	}

	return metricsMap, nil
}
