package kubernetes

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	metricsv1beta1 "k8s.io/metrics/pkg/apis/metrics/v1beta1"
)

// ListPods retrieves pod specifications across all namespaces.
func (c *Clients) ListPods(
	ctx context.Context,
) ([]corev1.Pod, error) {

	pods, err := c.Core.CoreV1().Pods("").List(
		ctx,
		metav1.ListOptions{},
	)

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pods: %w", err)
	}

	return pods.Items, nil
}

// ListPodMetrics retrieves live CPU and memory usage
// for pods across all namespaces.
func (c *Clients) ListPodMetrics(
	ctx context.Context,
) ([]metricsv1beta1.PodMetrics, error) {

	podMetrics, err := c.Metrics.MetricsV1beta1().
		PodMetricses("").
		List(ctx, metav1.ListOptions{})

	if err != nil {
		return nil, fmt.Errorf("failed to retrieve pod metrics: %w", err)
	}

	return podMetrics.Items, nil
}
